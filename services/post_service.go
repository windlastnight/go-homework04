package services

import (
	"errors"

	"gorm.io/gorm"

	"homework04/project/models"
	"homework04/project/utils"
)

type PostService struct {
	db *gorm.DB
}

func NewPostService(db *gorm.DB) *PostService {
	return &PostService{db: db}
}

func (s *PostService) CreatePost(userId uint, req models.CreatePostRequest) (*models.Post, error) {
	// 创建文章
	post := models.Post{
		Title:   req.Title,
		Content: req.Content,
		UserID:  userId,
	}

	if err := s.db.Create(&post).Error; err != nil {
		return nil, err
	}

	return &post, nil
}

func (s *PostService) GetPostByID(id int) (*models.Post, error) {
	var post models.Post
	if err := s.db.First(&post, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, utils.NewAppError(404, "post not found")
		}
		return nil, err
	}
	return &post, nil
}

func (s *PostService) GetPostList() (*[]models.Post, error) {
	var posts []models.Post
	if err := s.db.Find(&posts).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, utils.NewAppError(404, "post not found")
		}
		return nil, err
	}
	return &posts, nil
}

func (s *PostService) UpdatePost(author uint, req models.UpdatePostRequest) (*models.Post, error) {
	post, err := s.GetPostByID(req.PostID)
	if err != nil {
		return nil, err
	}

	if post.UserID != author {
		return nil, utils.NewAppError(410, "only author can modify")
	}

	post.Content = req.Content
	post.Title = req.Title

	if err := s.db.Save(post).Error; err != nil {
		return nil, err
	}

	return post, nil
}

func (s *PostService) DeletePost(author uint, postID int) error {
	post, err := s.GetPostByID(postID)
	if err != nil {
		return err
	}

	if post.UserID != author {
		return utils.NewAppError(410, "only author can modify")
	}

	if err := s.db.Delete(post).Error; err != nil {
		return err
	}

	return nil
}
