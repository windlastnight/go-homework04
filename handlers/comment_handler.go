package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"homework04/project/models"
	"homework04/project/services"
	"homework04/project/utils"
)

type CommentHandler struct {
	commentService *services.CommentService
}

func NewCommentHandler(commentService *services.CommentService) *CommentHandler {
	return &CommentHandler{
		commentService: commentService,
	}
}

func (h *CommentHandler) CreateComment(c *gin.Context) {
	var req models.CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, parseValidationErrors(err))
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		utils.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	comment, err := h.commentService.CreateComment(userID.(uint), req)
	if err != nil {
		utils.HandleError(c, err)
		return
	}

	utils.Success(c, models.CommentResponse{
		ID:        comment.ID,
		Content:   comment.Content,
		CreatedAt: comment.CreatedAt,
	})
}

func (h *CommentHandler) GetCommentList(c *gin.Context) {
	pid := c.Param("post_id")
	p, err := strconv.Atoi(pid)
	if err != nil {
		utils.HandleError(c, err)
	}
	posts, err := h.commentService.GetCommentList(p)
	if err != nil {
		utils.HandleError(c, err)
		return
	}

	utils.Success(c, posts)
}
