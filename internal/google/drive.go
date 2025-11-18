package google

import (
	"context"
	"fmt"
	"io"
	"os"

	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

type DriveService struct {
	service *drive.Service
	ctx     context.Context
}

type File struct {
	ID          string
	Name        string
	MimeType    string
	Size        int64
	CreatedTime string
	WebViewLink string
}

func NewDriveService() (*DriveService, error) {
	ctx := context.Background()
	client, err := getClient(ctx, drive.DriveReadonlyScope)
	if err != nil {
		return nil, fmt.Errorf("failed to get client: %w", err)
	}

	srv, err := drive.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("failed to create drive service: %w", err)
	}

	return &DriveService{
		service: srv,
		ctx:     ctx,
	}, nil
}

func (ds *DriveService) ListFiles(maxResults int64) ([]File, error) {
	query := "trashed=false"

	fileList, err := ds.service.Files.List().
		PageSize(maxResults).
		Q(query).
		Fields("files(id, name, mimeType, size, createdTime, webViewLink)").
		OrderBy("modifiedTime desc").
		Do()

	if err != nil {
		return nil, fmt.Errorf("failed to list files: %w", err)
	}

	files := make([]File, 0, len(fileList.Files))
	for _, f := range fileList.Files {
		files = append(files, File{
			ID:          f.Id,
			Name:        f.Name,
			MimeType:    f.MimeType,
			Size:        f.Size,
			CreatedTime: f.CreatedTime,
			WebViewLink: f.WebViewLink,
		})
	}

	return files, nil
}

func (ds *DriveService) SearchFiles(query string, maxResults int64) ([]File, error) {
	fullQuery := fmt.Sprintf("name contains '%s' and trashed=false", query)

	fileList, err := ds.service.Files.List().
		PageSize(maxResults).
		Q(fullQuery).
		Fields("files(id, name, mimeType, size, createdTime, webViewLink)").
		OrderBy("modifiedTime desc").
		Do()

	if err != nil {
		return nil, fmt.Errorf("failed to search files: %w", err)
	}

	files := make([]File, 0, len(fileList.Files))
	for _, f := range fileList.Files {
		files = append(files, File{
			ID:          f.Id,
			Name:        f.Name,
			MimeType:    f.MimeType,
			Size:        f.Size,
			CreatedTime: f.CreatedTime,
			WebViewLink: f.WebViewLink,
		})
	}

	return files, nil
}

func (ds *DriveService) DownloadFile(fileID, destPath string) error {
	resp, err := ds.service.Files.Get(fileID).Download()
	if err != nil {
		return fmt.Errorf("failed to download file: %w", err)
	}
	defer resp.Body.Close()

	out, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

func (ds *DriveService) ExportDocument(fileID, mimeType, destPath string) error {
	resp, err := ds.service.Files.Export(fileID, mimeType).Download()
	if err != nil {
		return fmt.Errorf("failed to export document: %w", err)
	}
	defer resp.Body.Close()

	out, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

func (ds *DriveService) GetFileContent(fileID string) (string, error) {
	// Try to export as plain text first
	resp, err := ds.service.Files.Export(fileID, "text/plain").Download()
	if err != nil {
		// If export fails, try direct download
		resp, err = ds.service.Files.Get(fileID).Download()
		if err != nil {
			return "", fmt.Errorf("failed to get file content: %w", err)
		}
	}
	defer resp.Body.Close()

	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read content: %w", err)
	}

	return string(content), nil
}

func (ds *DriveService) ListRecentDocuments(maxResults int64) ([]File, error) {
	query := "mimeType='application/vnd.google-apps.document' and trashed=false"

	fileList, err := ds.service.Files.List().
		PageSize(maxResults).
		Q(query).
		Fields("files(id, name, mimeType, size, createdTime, webViewLink)").
		OrderBy("modifiedTime desc").
		Do()

	if err != nil {
		return nil, fmt.Errorf("failed to list documents: %w", err)
	}

	files := make([]File, 0, len(fileList.Files))
	for _, f := range fileList.Files {
		files = append(files, File{
			ID:          f.Id,
			Name:        f.Name,
			MimeType:    f.MimeType,
			Size:        f.Size,
			CreatedTime: f.CreatedTime,
			WebViewLink: f.WebViewLink,
		})
	}

	return files, nil
}
