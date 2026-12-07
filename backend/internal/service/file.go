package service

import (
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/model"
	"github.com/gomanager/gomanager/internal/repository"
	"github.com/gomanager/gomanager/pkg/errcode"
	"github.com/gomanager/gomanager/pkg/storage"
)

var allowedFileExts = map[string]struct{}{
	".jpg": {}, ".jpeg": {}, ".png": {}, ".gif": {}, ".webp": {},
	".pdf": {}, ".doc": {}, ".docx": {}, ".xls": {}, ".xlsx": {},
	".csv": {}, ".txt": {}, ".zip": {},
}

// FileService 文件上传与元数据管理业务接口
type FileService interface {
	Upload(ctx context.Context, fh *multipart.FileHeader, uploaderID uint64, uploaderName string) (*dto.FileResp, error)
	List(ctx context.Context, q dto.FileQuery) ([]dto.FileResp, int64, error)
	Delete(ctx context.Context, id uint64) error
}

type fileService struct {
	repo      repository.FileRepository
	store     storage.Storage
	maxBytes  int64
}

func NewFileService(repo repository.FileRepository, store storage.Storage, maxSizeMB int64) FileService {
	if maxSizeMB <= 0 {
		maxSizeMB = 10
	}
	return &fileService{
		repo:     repo,
		store:    store,
		maxBytes: maxSizeMB * 1024 * 1024,
	}
}

func (s *fileService) Upload(ctx context.Context, fh *multipart.FileHeader, uploaderID uint64, uploaderName string) (*dto.FileResp, error) {
	if fh == nil || fh.Size <= 0 {
		return nil, errcode.ErrInvalidFile.WithMessage("上传文件不能为空")
	}
	if fh.Size > s.maxBytes {
		return nil, errcode.ErrInvalidFile.WithMessagef("文件大小超过限制（最大 %dMB）", s.maxBytes/(1024*1024))
	}

	ext := strings.ToLower(filepath.Ext(fh.Filename))
	if _, ok := allowedFileExts[ext]; !ok {
		return nil, errcode.ErrInvalidFile.WithMessage("不支持的文件类型: " + ext)
	}

	src, err := fh.Open()
	if err != nil {
		return nil, errcode.ErrInternalServer.Wrap(err)
	}
	defer src.Close()

	// 检测 MIME 类型并重置读取指针
	head := make([]byte, 512)
	n, _ := src.Read(head)
	mimeType := http.DetectContentType(head[:n])
	if _, err := src.Seek(0, 0); err != nil {
		return nil, errcode.ErrInternalServer.Wrap(err)
	}

	now := time.Now()
	storageKey := fmt.Sprintf("%04d/%02d/%s%s", now.Year(), int(now.Month()), uuid.NewString(), ext)

	url, err := s.store.Put(ctx, storageKey, src, fh.Size, mimeType)
	if err != nil {
		return nil, errcode.ErrInternalServer.Wrap(err)
	}

	rec := &model.SysFile{
		OrigName:     filepath.Base(fh.Filename),
		StorageKey:   storageKey,
		StorageType:  s.store.Driver(),
		MimeType:     mimeType,
		Size:         fh.Size,
		URL:          url,
		UploaderID:   uploaderID,
		UploaderName: uploaderName,
	}
	if err := s.repo.Create(ctx, rec); err != nil {
		_ = s.store.Delete(ctx, storageKey)
		return nil, errcode.ErrInternalServer.Wrap(err)
	}

	resp := toFileResp(rec)
	return &resp, nil
}

func (s *fileService) List(ctx context.Context, q dto.FileQuery) ([]dto.FileResp, int64, error) {
	files, total, err := s.repo.List(ctx, q)
	if err != nil {
		return nil, 0, errcode.ErrInternalServer.Wrap(err)
	}
	res := make([]dto.FileResp, 0, len(files))
	for i := range files {
		res = append(res, toFileResp(&files[i]))
	}
	return res, total, nil
}

func (s *fileService) Delete(ctx context.Context, id uint64) error {
	rec, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return errcode.ErrNotFound
		}
		return errcode.ErrInternalServer.Wrap(err)
	}

	if err := s.store.Delete(ctx, rec.StorageKey); err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	return nil
}

func toFileResp(f *model.SysFile) dto.FileResp {
	return dto.FileResp{
		ID:           f.ID,
		OrigName:     f.OrigName,
		StorageKey:   f.StorageKey,
		StorageType:  f.StorageType,
		MimeType:     f.MimeType,
		Size:         f.Size,
		URL:          f.URL,
		UploaderID:   f.UploaderID,
		UploaderName: f.UploaderName,
		CreatedAt:    f.CreatedAt,
	}
}
