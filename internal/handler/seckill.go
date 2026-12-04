package handler

import (
	"errors"
	"flash-sale/internal/repository"
	"flash-sale/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type SecReq struct {
	ProductId int64 `json:"product_id"`
	UserId    int64 `json:"user_id"`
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
