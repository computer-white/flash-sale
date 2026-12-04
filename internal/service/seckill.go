package service

import (
	"context"
	"errors"
	"flash-sale/internal/model"
	"flash-sale/internal/repository"
	"log"
	"strconv"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const (
	SECKILL_SCRIPT = "-- KEYS[1] = 库存的 key (例如 seckill:stock:1)\n" +
		"-- KEYS[2] = 用户集合的 key (例如 seckill:users:1)\n" +
		"-- ARGV[1] = 当前用户 id\n\n" +
		"-- 1. 检查用户是否已经买过\n" +
		"if redis.call('SISMEMBER', KEYS[2], ARGV[1]) == 1 then\n    return 2 -- 2 代表重复购买\nend\n\n" +
		"-- 2. 检查库存\n" +
		"local stock = tonumber(redis.call('GET', KEYS[1]))\nif stock <= 0 then\n    return 1 -- 1 代表库存不足\nend\n\n" +
		"-- 3. 扣减库存，并记录用户\n" +
		"redis.call('DECR', KEYS[1])\n" +
		"redis.call('SADD', KEYS[2], ARGV[1])\n" +
		"return 0 -- 0 代表成功"
)

type SeckillService struct {
	db        *gorm.DB
	rdb       *redis.Client
	product   *repository.RepoProduct
	order     *repository.RepoOrder
	orderChan chan *model.Order
	closeOnce sync.Once

	baseCtx context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup
}

func NewSeckillService(db *gorm.DB, rdb *redis.Client, product *repository.RepoProduct, order *repository.RepoOrder) *SeckillService {
	ctx, cancel := context.WithCancel(context.Background())
	s := &SeckillService{
		db:        db,
		rdb:       rdb,
		product:   product,
		order:     order,
		orderChan: make(chan *model.Order, 1000),
		closeOnce: sync.Once{},
		baseCtx:   ctx,
		cancel:    cancel,
		wg:        sync.WaitGroup{},
	}
	s.wg.Add(1)
	go s.startConsumer()
	return s
}

func (s *SeckillService) processOrder(order *model.Order) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 根据事务句柄拿到对应的表db
		p := s.product.WithTx(tx)
		o := s.order.WithTx(tx)

		// 减库存
		affected, err := p.DescStock(ctx, order.ProductId)
		if err != nil {
			return err
		}
		if affected == 0 {
			if _, err := p.List(ctx, order.ProductId); err != nil {
				return err
			}
			return repository.ErrSoldOut // 库存不足
		}

		// 建立订单
		if err = o.Create(ctx, order); err != nil {
			return err
		}
		return nil
	})
	return err
}

func (s *SeckillService) startConsumer() {
	defer s.wg.Done()
	for {
		select {
		case order := <-s.orderChan:
			err := s.processOrder(order)
			if err != nil {
				log.Printf("消费订单失败: %v, order: %+v", err, order)
			}
		case <-s.baseCtx.Done():
			log.Println("收到退出信号，开始处理剩余订单...")
			for order := range s.orderChan {
				// 这里可以复用上面的落库逻辑
				err := s.processOrder(order)
				if err != nil {
					log.Printf("退出时，消费订单失败: %v, order: %+v", err, order)
				}
			}
			return

		}
	}
}

func (s *SeckillService) Close() {
	s.closeOnce.Do(func() {
		s.cancel()         // 1. 通知 Worker 准备退出
		close(s.orderChan) // 2. 关闭 channel
		s.wg.Wait()        // 3. 阻塞等待 Worker
	})
}

func (s *SeckillService) SecKill(ctx context.Context, produceID, userID int64) error {
	key1 := "seckill:stock:" + strconv.FormatInt(produceID, 10) // 库存 key
	key2 := "seckill:users:" + strconv.FormatInt(produceID, 10) // 商品被哪些用户购买的集合 key
	script := redis.NewScript(SECKILL_SCRIPT)
	n, err := script.Run(ctx, s.rdb, []string{key1, key2}, userID).Result()
	if err != nil {
		return err
	}
	v, ok := n.(int64)
	if !ok {
		return errors.New("unexpected lua script result")
	}
	if v == 1 {
		return repository.ErrSoldOut
	} else if v == 2 {
		return repository.ErrDuplicateOrder
	}

	// 建立订单
	order := &model.Order{
		ProductId: produceID,
		UserId:    userID,
	}
	select {
	case s.orderChan <- order:
		return nil
	default:
		s.rdb.Incr(ctx, key1)
		s.rdb.SRem(ctx, key2, userID)
		return errors.New("系统繁忙，请稍后再试")
	}
}
