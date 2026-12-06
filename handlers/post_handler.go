package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"homework04/project/models"
	"homework04/project/services"
	"homework04/project/utils"
)

type PostHandler struct {
	postService    *services.PostService
	commentService *services.CommentService
}

func NewPostHandler(postService *services.PostService, commentService *services.CommentService) *PostHandler {
	return &PostHandler{
		postService: postService,
	}
}

func (h *PostHandler) CreatePost(c *gin.Context) {
	var req models.CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, parseValidationErrors(err))
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		utils.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	post, err := h.postService.CreatePost(userID.(uint), req)
	if err != nil {
		utils.HandleError(c, err)
		return
	}

	utils.Success(c, models.PostResponse{
		ID:        post.ID,
		Title:     post.Title,
		Content:   post.Content,
		CreatedAt: post.CreatedAt,
	})
}

func (h *PostHandler) GetPostDetail(c *gin.Context) {
	// userID, exists := c.Get("userID")
	// if !exists {
	// 	utils.Error(c, http.StatusUnauthorized, "Unauthorized")
	// 	return
	// }
	pid := c.Param("post_id")
	p, err := strconv.Atoi(pid)
	if err != nil {
		utils.HandleError(c, err)
	}
	post, err := h.postService.GetPostByID(p)
	if err != nil {
		utils.HandleError(c, err)
		return
	}

	utils.Success(c, models.PostResponse{
		ID:        post.ID,
		Title:     post.Title,
		Content:   post.Content,
		CreatedAt: post.CreatedAt,
	})
}

func (h *PostHandler) DeletePost(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		utils.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}
	pid := c.Param("post_id")
	p, err := strconv.Atoi(pid)
	if err != nil {
		utils.HandleError(c, err)
	}
	err = h.postService.DeletePost(userID.(uint), p)
	if err != nil {
		utils.Success(c, nil)
		return
	}

	if err := h.commentService.DeleteComment(p); err != nil {
		utils.Success(c, nil)
		return
	}

	utils.Success(c, nil)
}

func (h *PostHandler) GetPostList(c *gin.Context) {
	posts, err := h.postService.GetPostList()
	if err != nil {
		utils.HandleError(c, err)
		return
	}

	utils.Success(c, posts)
}

func (h *PostHandler) UpdatePost(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		utils.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req models.UpdatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, parseValidationErrors(err))
		return
	}

	post, err := h.postService.UpdatePost(userID.(uint), req)
	if err != nil {
		utils.HandleError(c, err)
		return
	}

	utils.Success(c, models.PostResponse{
		ID:        post.ID,
		Title:     post.Title,
		Content:   post.Content,
		CreatedAt: post.CreatedAt,
	})
}
