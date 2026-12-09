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
		postService:    postService,
		commentService: commentService,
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
		return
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
		utils.Error(c, http.StatusBadRequest, "post_id 必须是数字")
		return
	}
	err = h.postService.DeletePostWithComments(userID.(uint), p)
	if err != nil {
		utils.HandleError(c, err)
		return
	}

	utils.Success(c, nil)
}

func (h *PostHandler) GetPostList(c *gin.Context) {
	page := c.Query("page")
	size := c.Query("size")
	p, err := strconv.Atoi(page)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "page must be a number")
		return
	}
	s, err := strconv.Atoi(size)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "size must be a number")
		return
	}
	posts, total, err := h.postService.GetPostList(p, s)
	if err != nil {
		utils.HandleError(c, err)
		return
	}

	postResponses := make([]models.PostResponse, 0, len(posts))
	for _, post := range posts {
		postResponses = append(postResponses, models.PostResponse{
			ID:        post.ID,
			Title:     post.Title,
			Content:   post.Content,
			CreatedAt: post.CreatedAt,
		})
	}

	utils.Success(c, models.PostListResponse{
		Posts: postResponses,
		Total: total,
	})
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
