package services

import (
	"errors"

	"gorm.io/gorm"

	"homework04/project/models"
	"homework04/project/utils"
)

type CommentService struct {
	db          *gorm.DB
	postService *PostService
}

func NewCommentService(db *gorm.DB, postService *PostService) *CommentService {
	return &CommentService{db: db, postService: postService}
}

func (s *CommentService) CreateComment(userID uint, req models.CreateCommentRequest) (*models.Comment, error) {
	// 检查文章是否存在
	var post models.Post
	if err := s.db.First(&post, req.PostID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, utils.NewAppError(404, "post not found")
		}
		return nil, err
	}
	// 创建用户
	comment := models.Comment{
		Content: req.Content,
		PostID:  req.PostID,
		UserID:  userID,
	}

	if err := s.db.Create(&comment).Error; err != nil {
		return nil, err
	}

	return &comment, nil
}

func (s *CommentService) GetCommentList(postID int) (*[]models.Comment, error) {
	var comments []models.Comment
	if err := s.db.Where("post_id = ?", postID).Find(&comments).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, utils.NewAppError(404, "comment not found")
		}
		return nil, err
	}
	return &comments, nil
}

func (s *CommentService) DeleteComment(postID int) error {
	return s.db.Where("post_id = ?", postID).Delete(&models.Comment{}).Error
}
