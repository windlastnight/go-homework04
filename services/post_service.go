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

func (s *PostService) GetPostList(page, size int) ([]models.Post, int64, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	var total int64
	if err := s.db.Model(&models.Post{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var posts []models.Post
	err := s.db.Offset((page - 1) * size).Limit(size).Order("id DESC").Find(&posts).Error
	if posts == nil {
		posts = []models.Post{} // 保证序列化成 []
	}
	return posts, total, err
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

func (s *PostService) DeletePostWithComments(author uint, postID int) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		post, err := s.GetPostByID(postID)
		if err != nil {
			return err
		}
		if post.UserID != author {
			return utils.NewAppError(403, "only author can modify")
		}
		if err := tx.Where("post_id = ?", postID).Delete(&models.Comment{}).Error; err != nil {
			return err
		}
		return tx.Delete(post).Error
	})
}
