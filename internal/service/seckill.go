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
	SECKILL_SCRIPT = "-- KEYS[1] = inventory key (eg: seckill:stock:1)\n" +
		"-- KEYS[2] = collections of users key (eg: seckill:users:1)\n" +
		"-- ARGV[1] =  id\n" +
		"-- return val 1 (insufficient stock) 2 (repeat purchase) 0(success)\n\n" +
		"-- 1. Check if the user has already made a purchase\n" +
		"if redis.call('SISMEMBER', KEYS[2], ARGV[1]) == 1 then\n    return 2\nend\n\n" +
		"-- 2. Check inventory\n" +
		"local stock = tonumber(redis.call('GET', KEYS[1]))\nif stock <= 0 then\n    return 1\nend\n\n" +
		"-- 3. Deduct inventory and record users\n" +
		"redis.call('DECR', KEYS[1])\n" +
		"redis.call('SADD', KEYS[2], ARGV[1])\n\n" +
		"return 0"
)

var (
	ErrUnauthorizedOpOrder    = errors.New("unauthorized to operate this order")
	ErrCannotCancel           = errors.New("this order cannot be canceled")
	ErrSystemBusy             = errors.New("the system is busy. please try again later")
	ErrUnexpectedLuaScriptRes = errors.New("unexpected lua script result")
	ErrOrderCanceled          = errors.New("order already canceled or not found")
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

		// incr stock
		affected, err := p.DescStock(ctx, order.ProductId)
		if err != nil {
			return err
		}
		if affected == 0 {
			if _, err := p.ListProduct(ctx, order.ProductId); err != nil {
				return err
			}
			return repository.ErrSoldOut // insufficient stock
		}

		// create order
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
				log.Printf("consumer order failed: %v, order: %+v", err, order)
			}
		case <-s.baseCtx.Done():
			log.Println("received the exit signal, starting to process remaining orders...")
			for order := range s.orderChan {
				err := s.processOrder(order)
				if err != nil {
					log.Printf("consumer order failed upon exit: %v, order: %+v", err, order)
				}
			}
			return

		}
	}
}

func (s *SeckillService) Close() {
	s.closeOnce.Do(func() {
		s.cancel()         // 1. notify Worker to prepare to exit
		close(s.orderChan) // 2. close channel
		s.wg.Wait()        // 3. blocking wait Worker
	})
}

func (s *SeckillService) SecKill(ctx context.Context, produceID, userID int64) error {
	keyStock := "seckill:stock:" + strconv.FormatInt(produceID, 10) // inventory key
	keyUsers := "seckill:users:" + strconv.FormatInt(produceID, 10) // collections of products purchased by which users key
	script := redis.NewScript(SECKILL_SCRIPT)
	n, err := script.Run(ctx, s.rdb, []string{keyStock, keyUsers}, userID).Result()
	if err != nil {
		return err
	}
	v, ok := n.(int64)
	if !ok {
		return ErrUnexpectedLuaScriptRes
	}
	if v == 1 {
		return repository.ErrSoldOut
	} else if v == 2 {
		return repository.ErrDuplicateOrder
	}

	// create order
	order := &model.Order{
		ProductId: produceID,
		UserId:    userID,
		Status:    model.OrderStatusPending,
	}
	select {
	case s.orderChan <- order:
		return nil
	default:
		s.rdb.Incr(ctx, keyStock)
		s.rdb.SRem(ctx, keyUsers, userID)
		return ErrSystemBusy
	}
}

func (s *SeckillService) ListByUser(ctx context.Context, userID int64) ([]model.Order, error) {
	return s.order.ListByUser(ctx, userID)
}

func (s *SeckillService) GetById(ctx context.Context, id int64) (*model.Order, error) {
	return s.order.GetById(ctx, id)
}

func (s *SeckillService) CancelOrder(ctx context.Context, orderID, userID int64) error {
	// 1. query order information
	order, err := s.order.GetById(ctx, orderID)
	if err != nil {
		return err
	}

	if order.UserId != userID {
		return ErrUnauthorizedOpOrder
	}

	if order.Status != 0 {
		return ErrCannotCancel
	}

	// 2. start transaction
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		o := s.order.WithTx(tx)
		p := s.product.WithTx(tx)

		// 1. optimistic lock cancels order
		affected, err := o.CancelOrder(ctx, orderID)
		if err != nil {
			return err
		}

		if affected == 0 {
			return ErrOrderCanceled
		}

		// 2. roll back mysql inventory
		affectedStock, err := p.IncrStock(ctx, order.ProductId)
		if err != nil {
			return err
		}

		// product not found
		if affectedStock == 0 {
			return repository.ErrNotFound
		}
		return nil
	})

	if err != nil {
		return err
	}

	// 3. roll back redis
	keyStock := "seckill:stock:" + strconv.FormatInt(order.ProductId, 10) // 库存 key
	keyUsers := "seckill:users:" + strconv.FormatInt(order.ProductId, 10) // 商品被哪些用户购买的集合 key

	pipe := s.rdb.Pipeline()
	pipe.Incr(ctx, keyStock)
	pipe.SRem(ctx, keyUsers, order.UserId)
	_, err = pipe.Exec(ctx)
	if err != nil {
		log.Printf("[Serious Alert] order cancallation successful, "+
			"but redis inventory rollback failed! "+
			"Manual intervention required, order_id: %d, err: %v", orderID, err)
	}
	return err
}

func (s *SeckillService) InitStockToRedis(ctx context.Context) error {
	products, err := s.product.ListProducts(ctx)
	if err != nil {
		return err
	}

	for _, product := range products {
		key := "seckill:stock:" + strconv.FormatInt(product.Id, 10)
		s.rdb.Set(ctx, key, product.Stock, 0)
		log.Printf("%s key has been written to redis, val: %v", key, product.Stock)
	}
	return nil
}
