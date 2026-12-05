package handler

import (
	"errors"
	"flash-sale/internal/repository"
	"flash-sale/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type SecReq struct {
	ProductId int64 `json:"product_id"`
	UserId    int64 `json:"user_id"`
}

type CancelReq struct {
	UserId int64 `json:"user_id"`
}

func SecKill(s *service.SeckillService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req SecReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":  http.StatusBadRequest,
				"error": err.Error(),
			})
			return
		}

		productId, userId := req.ProductId, req.UserId
		if err := s.SecKill(c.Request.Context(), productId, userId); err != nil {
			switch {
			case errors.Is(err, repository.ErrSoldOut) || errors.Is(err, repository.ErrDuplicateOrder):
				c.JSON(http.StatusConflict, gin.H{"code": http.StatusConflict, "error": err.Error()})
			case errors.Is(err, repository.ErrNotFound):
				c.JSON(http.StatusNotFound, gin.H{"code": http.StatusNotFound, "error": err.Error()})
			default:
				c.JSON(http.StatusInternalServerError, gin.H{"code": http.StatusInternalServerError, "error": err.Error()})
			}
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"code": http.StatusOK,
		})
	}
}

func ListOrders(s *service.SeckillService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDStr := c.Query("user_id")
		userID, err := strconv.ParseInt(userIDStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":  http.StatusBadRequest,
				"error": err.Error(),
			})
			return
		}

		orders, err := s.ListByUser(c.Request.Context(), userID)
		if err != nil {
			if !errors.Is(err, repository.ErrNotFoundOrders) {
				c.JSON(http.StatusInternalServerError, gin.H{
					"code":  http.StatusInternalServerError,
					"error": err.Error(),
				})
				return
			}
		}
		c.JSON(http.StatusOK, gin.H{
			"code":   http.StatusOK,
			"orders": orders,
		})
	}
}

func GetOrder(s *service.SeckillService) gin.HandlerFunc {
	return func(c *gin.Context) {
		orderIDStr := c.Param("id")
		orderID, err := strconv.ParseInt(orderIDStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":  http.StatusBadRequest,
				"error": err.Error(),
			})
			return
		}
		order, err := s.GetById(c.Request.Context(), orderID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFoundOrder) {
				c.JSON(http.StatusNotFound, gin.H{
					"code":  http.StatusNotFound,
					"error": err.Error(),
				})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":  http.StatusInternalServerError,
				"error": err.Error(),
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"code":  http.StatusOK,
			"order": order,
		})
	}
}

func CancelOrder(s *service.SeckillService) gin.HandlerFunc {
	return func(c *gin.Context) {
		orderIDStr := c.Param("id")
		orderID, err := strconv.ParseInt(orderIDStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":  http.StatusBadRequest,
				"error": err.Error(),
			})
			return
		}
		var req CancelReq
		if err = c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":  http.StatusBadRequest,
				"error": err.Error(),
			})
			return
		}
		userID := req.UserId

		err = s.CancelOrder(c.Request.Context(), orderID, userID)
		if err != nil {
			switch {
			case errors.Is(err, service.ErrUnauthorizedOpOrder) || errors.Is(err, service.ErrCannotCancel):
				c.JSON(http.StatusBadRequest, gin.H{
					"code":  http.StatusBadRequest,
					"error": err.Error(),
				})
			case errors.Is(err, service.ErrOrderCanceled):
				c.JSON(http.StatusOK, gin.H{
					"code": http.StatusOK,
				})
			case errors.Is(err, repository.ErrNotFound):
				c.JSON(http.StatusNotFound, gin.H{
					"code":  http.StatusNotFound,
					"error": err.Error(),
				})
			default:
				c.JSON(http.StatusInternalServerError, gin.H{
					"code":  http.StatusInternalServerError,
					"error": err.Error(),
				})
			}
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"code": http.StatusOK,
		})
	}
}
