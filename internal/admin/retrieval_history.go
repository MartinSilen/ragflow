package admin

import (
	"encoding/json"
	"errors"
	"math"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ragflow/internal/common"
	"ragflow/internal/dao"
	"ragflow/internal/entity"
)

func (h *Handler) ListRetrievalRequests(c *gin.Context) {
	page, pageSize, err := common.ParsePagination(c.Request.URL.Query())
	if err != nil {
		common.RespondError(c, common.CodeBadRequest, err.Error())
		return
	}
	if (page - 1) > math.MaxInt/pageSize {
		common.RespondError(c, common.CodeBadRequest, "page is too large")
		return
	}
	query := dao.DB.WithContext(c.Request.Context()).Model(&entity.RetrievalRequest{})
	if id := strings.TrimSpace(c.Query("id")); id != "" {
		query = query.Where("id = ?", id)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		common.RespondError(c, common.CodeServerError, "could not count retrieval requests")
		return
	}
	rows := make([]entity.RetrievalRequest, 0)
	err = query.Omit("chunks").Order("created_at DESC, id DESC").Limit(pageSize).Offset((page - 1) * pageSize).Find(&rows).Error
	if err != nil {
		common.RespondError(c, common.CodeServerError, "could not list retrieval requests")
		return
	}
	common.RespondSuccessList(c, rows, "Retrieval requests", total)
}

func (h *Handler) GetRetrievalRequest(c *gin.Context) {
	var row entity.RetrievalRequest
	err := dao.DB.WithContext(c.Request.Context()).Take(&row, "id = ?", c.Param("id")).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		common.RespondError(c, common.CodeNotFound, "retrieval request not found")
		return
	}
	if err != nil || !json.Valid([]byte(row.Chunks)) {
		common.RespondError(c, common.CodeServerError, "could not load retrieval request")
		return
	}
	common.RespondSuccess(c, struct {
		entity.RetrievalRequest
		Chunks json.RawMessage `json:"chunks"`
	}{RetrievalRequest: row, Chunks: json.RawMessage(row.Chunks)}, "Retrieval request")
}
