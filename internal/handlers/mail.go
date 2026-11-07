package handlers

import (
	"net/http"

	"github.com/XIAOR1Ck/localsewa-backend/internal/service"
	"github.com/gin-gonic/gin"
)

type MailHandler struct {
	svc *service.MailService
}

func NewMailHandler(mailSVC *service.MailService) *MailHandler {
	return &MailHandler{svc: mailSVC}
}

func (h *MailHandler) MailTo(c *gin.Context) {
	var data service.MailFormat
	c.BindJSON(&data)
	if err := h.svc.SendTestMail(data); err != nil {
		c.JSON(http.StatusInternalServerError, Response{Success: false, Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, Response{Success: true, Message: "Mail Sent SuccessFully"})
}
