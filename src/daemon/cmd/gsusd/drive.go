package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	"golang.org/x/oauth2"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/option"
)

type driveManager struct {
	auth *authManager
}

func (manager *driveManager) ListRootFiles(ctx context.Context) ([]string, error) {
	source, err := manager.auth.accessTokenSource()
	if err != nil {
		return nil, err
	}

	client := oauth2.NewClient(ctx, source)
	service, err := drive.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("create Google Drive client: %w", err)
	}

	log.Print("listing Google Drive root files")
	files := make([]string, 0)
	pageToken := ""
	for {
		call := service.Files.List().
			Q("'root' in parents and trashed = false").
			PageSize(1000).
			Fields("nextPageToken,files(name,mimeType)").
			OrderBy("folder,name")
		if pageToken != "" {
			call = call.PageToken(pageToken)
		}

		page, err := call.Context(ctx).Do()
		if err != nil {
			var apiError *googleapi.Error
			if errors.As(err, &apiError) && apiError.Code == 401 {
				manager.auth.markNeedsLogin("Google authorization expired or was revoked. Run `gsus login` again.")
				return nil, errors.New("Google authorization expired or was revoked; run `gsus login` again")
			}
			return nil, fmt.Errorf("list Google Drive root files: %w", err)
		}

		for _, file := range page.Files {
			name := file.Name
			if file.MimeType == "application/vnd.google-apps.folder" {
				name += "/"
			}
			files = append(files, name)
		}
		pageToken = page.NextPageToken
		if pageToken == "" {
			break
		}
	}

	log.Printf("listed %d Google Drive root files", len(files))
	return files, nil
}
