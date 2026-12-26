package google

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"assess/internal/store"

	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

type DriveGateway struct {
	ctx   context.Context
	store *store.Store
	svc   *drive.Service
}

func NewDriveGateway(ctx context.Context, client *http.Client, appStore *store.Store) (*DriveGateway, error) {

	if client == nil {
		return nil, fmt.Errorf(
			"Google authentication client is nil",
		)
	}

	svc, err := drive.NewService(ctx, option.WithHTTPClient(client))

	if err != nil {
		return nil, fmt.Errorf(
			"create Google Drive service: %w",
			err,
		)
	}

	return &DriveGateway{
		ctx:   ctx,
		store: appStore,
		svc:   svc,
	}, nil
}

// ShareFile gives a user access to a Google Drive file.
// ShareFile gives a user Editor access to a Google Drive file.
func (g *DriveGateway) ShareFile(fileID string, email string, role string) error {

	fileID = strings.TrimSpace(fileID)
	email = strings.TrimSpace(email)
	role = strings.TrimSpace(role)

	if fileID == "" {
		return fmt.Errorf("file ID is required")
	}

	if email == "" {
		return fmt.Errorf("email address is required")
	}

	if role == "" {
		role = "writer"
	}

	// Retrieve existing permissions.
	permissions, err := g.ListPermissions(fileID)

	if err != nil {
		return fmt.Errorf(
			"check existing permissions: %w",
			err,
		)
	}

	// Check whether this email already has access.
	for _, permission := range permissions {

		if permission.Type != "user" {
			continue
		}

		if !strings.EqualFold(
			strings.TrimSpace(permission.EmailAddress),
			email,
		) {
			continue
		}

		if permission.Role == role {
			// Already has the requested access.
			return nil
		}

		return fmt.Errorf(
			"%s already has access with role %s",
			email,
			permission.Role,
		)
	}

	// Create a new permission.
	permission := &drive.Permission{
		Type:         "user",
		Role:         role,
		EmailAddress: email,
	}

	_, err = g.svc.Permissions.Create(
		fileID,
		permission,
	).
		SendNotificationEmail(true).
		Fields("id,emailAddress,role").
		Context(g.ctx).
		Do()

	if err != nil {
		return fmt.Errorf(
			"failed to share file with %s: %w",
			email,
			err,
		)
	}

	return nil
}

func (g *DriveGateway) ListFiles(query string) ([]*drive.File, error) {

	if query == "" {
		return nil, fmt.Errorf(
			"query is empty",
		)
	}

	fileList, err := g.svc.Files.List().
		Q(query).
		PageSize(10).
		Fields("files(id, name)").
		Context(g.ctx).
		Do()

	if err != nil {
		return nil, fmt.Errorf(
			"list files: %w",
			err,
		)
	}

	return fileList.Files, nil
}

// ListPermissions retrieves all permissions assigned to a Drive file.
func (g *DriveGateway) ListPermissions(fileID string) ([]*drive.Permission, error) {

	fileID = strings.TrimSpace(fileID)

	if fileID == "" {
		return nil, fmt.Errorf("file ID is required")
	}

	var permissions []*drive.Permission
	pageToken := ""

	for {
		request := g.svc.Permissions.List(fileID).
			Fields("nextPageToken,permissions(id,type,emailAddress,displayName,role)").
			PageSize(100).
			SupportsAllDrives(true).
			Context(g.ctx)

		if pageToken != "" {
			request.PageToken(pageToken)
		}

		response, err := request.Do()

		if err != nil {
			return nil, fmt.Errorf(
				"failed to retrieve file permissions: %w",
				err,
			)
		}

		permissions = append(
			permissions,
			response.Permissions...,
		)

		pageToken = response.NextPageToken

		if pageToken == "" {
			break
		}
	}

	return permissions, nil
}

// RemovePermission removes a specific permission from a Drive file.
func (g *DriveGateway) RemovePermission(fileID string, permissionID string) error {

	fileID = strings.TrimSpace(fileID)
	permissionID = strings.TrimSpace(permissionID)

	if fileID == "" {
		return fmt.Errorf("file ID is required")
	}

	if permissionID == "" {
		return fmt.Errorf("permission ID is required")
	}

	err := g.svc.Permissions.Delete(
		fileID,
		permissionID,
	).
		SupportsAllDrives(true).
		Context(g.ctx).
		Do()

	if err != nil {
		return fmt.Errorf(
			"failed to remove permission: %w",
			err,
		)
	}

	return nil
}

func (g *DriveGateway) InitStartPageToken() (string, error) {

	response, err := g.svc.Changes.GetStartPageToken().Do()

	if err != nil {
		return "", fmt.Errorf(
			"get Drive start page token: %w",
			err,
		)
	}

	token := response.StartPageToken

	if token == "" {
		return "", fmt.Errorf(
			"Google Drive returned an empty start page token",
		)
	}

	return token, nil
}

func (g *DriveGateway) GetChanges() ([]*drive.Change, error) {

	token := g.store.GetDriveStartPageToken()

	if token == "" {
		token, err := g.InitStartPageToken()

		if err != nil {
			return nil, err
		}

		if err := g.store.SetDriveStartPageToken(token); err != nil {
			return nil, fmt.Errorf(
				"save Drive start page token: %w",
				err,
			)
		}

		// Same behavior as the old JavaScript service.
		return []*drive.Change{}, nil
	}

	response, err := g.svc.Changes.List(token).
		Spaces("drive").
		Fields(
			"changes(fileId,file(name,mimeType,modifiedTime,trashed)),newStartPageToken,nextPageToken",
		).
		Do()

	if err != nil {
		return nil, fmt.Errorf(
			"get Drive changes: %w",
			err,
		)
	}

	if response.NewStartPageToken != "" {

		if err := g.store.SetDriveStartPageToken(
			response.NewStartPageToken,
		); err != nil {
			return nil, fmt.Errorf(
				"save new Drive page token: %w",
				err,
			)
		}
	}

	return response.Changes, nil
}

// handling pagination for changes
func (g *DriveGateway) GetAllChanges() ([]*drive.Change, error) {

	token := g.store.GetDriveStartPageToken()

	if token == "" {

		token, err := g.InitStartPageToken()
		if err != nil {
			return nil, err
		}

		if err := g.store.SetDriveStartPageToken(token); err != nil {
			return nil, err
		}

		return []*drive.Change{}, nil
	}

	var changes []*drive.Change

	pageToken := token

	for pageToken != "" {

		response, err := g.svc.Changes.List(pageToken).
			Spaces("drive").
			Fields(
				"changes(fileId,file(name,mimeType,modifiedTime,trashed)),nextPageToken,newStartPageToken",
			).
			Do()

		if err != nil {
			return nil, fmt.Errorf(
				"get Drive changes: %w",
				err,
			)
		}

		changes = append(
			changes,
			response.Changes...,
		)

		if response.NextPageToken != "" {
			pageToken = response.NextPageToken
			continue
		}

		if response.NewStartPageToken != "" {
			if err := g.store.SetDriveStartPageToken(
				response.NewStartPageToken,
			); err != nil {
				return nil, fmt.Errorf(
					"save Drive page token: %w",
					err,
				)
			}
		}

		break
	}

	return changes, nil
}

// File lookup
func (g *DriveGateway) GetFile(fileID string) (*drive.File, error) {

	if fileID == "" {
		return nil, fmt.Errorf(
			"file ID is empty",
		)
	}

	file, err := g.svc.Files.Get(fileID).
		Fields(
			"id,name,mimeType,modifiedTime,trashed,webViewLink",
		).
		Do()

	if err != nil {
		return nil, fmt.Errorf(
			"get Drive file %s: %w",
			fileID,
			err,
		)
	}

	return file, nil
}

func (g *DriveGateway) FindFile(name string, parentID string, mimeType string) (*drive.File, error) {

	if name == "" {
		return nil, fmt.Errorf("file name is empty")
	}

	query := fmt.Sprintf(
		"name = '%s' and trashed = false",
		escapeDriveQuery(name),
	)

	if parentID != "" {
		query += fmt.Sprintf(
			" and '%s' in parents",
			parentID,
		)
	}

	if mimeType != "" {
		query += fmt.Sprintf(
			" and mimeType = '%s'",
			mimeType,
		)
	}

	response, err := g.svc.Files.List().
		Q(query).
		Spaces("drive").
		PageSize(100).
		Fields("files(id,name,mimeType,parents)").
		Context(g.ctx).
		Do()

	if err != nil {
		return nil, fmt.Errorf(
			"find Drive file %q: %w",
			name,
			err,
		)
	}

	if len(response.Files) == 0 {
		return nil, nil
	}

	return response.Files[0], nil
}

// spreadsheet file search
func (g *DriveGateway) FindSpreadsheet(name string) ([]*drive.File, error) {

	if name == "" {
		return nil, fmt.Errorf(
			"spreadsheet name is empty",
		)
	}

	query := fmt.Sprintf(
		"name = '%s' and mimeType = 'application/vnd.google-apps.spreadsheet' and trashed = false",
		name,
	)

	response, err := g.svc.Files.List().
		Q(query).
		Spaces("drive").
		Fields(
			"files(id,name,mimeType,modifiedTime,webViewLink)",
		).
		Do()

	if err != nil {
		return nil, fmt.Errorf(
			"find spreadsheet %q: %w",
			name,
			err,
		)
	}

	return response.Files, nil
}

// OPerations
func (g *DriveGateway) CreateFolder(name string, parentID string) (*drive.File, error) {

	if name == "" {
		return nil, fmt.Errorf("folder name is empty")
	}

	file := &drive.File{
		Name:     name,
		MimeType: "application/vnd.google-apps.folder",
	}

	if parentID != "" {
		file.Parents = []string{parentID}
	}

	result, err := g.svc.Files.Create(file).
		Fields("id,name,mimeType,parents").
		Context(g.ctx).
		Do()

	if err != nil {
		return nil, fmt.Errorf(
			"create Drive folder %q: %w",
			name,
			err,
		)
	}

	return result, nil
}

func (g *DriveGateway) MoveFile(fileID string, parentID string) error {

	if fileID == "" {
		return fmt.Errorf("file ID is empty")
	}

	if parentID == "" {
		return fmt.Errorf("parent ID is empty")
	}

	_, err := g.svc.Files.Update(
		fileID,
		&drive.File{},
	).
		AddParents(parentID).
		RemoveParents("root").
		Fields("id,name,parents").
		Context(g.ctx).
		Do()

	if err != nil {
		return fmt.Errorf(
			"move file %s to folder %s: %w",
			fileID,
			parentID,
			err,
		)
	}

	return nil
}

// Helpers
func escapeDriveQuery(value string) string {
	return strings.ReplaceAll(value, "'", "\\'")
}

func (g *DriveGateway) FindOrCreateFolder(name string, parentID string) (*drive.File, error) {

	existing, err := g.FindFile(
		name,
		parentID,
		"application/vnd.google-apps.folder",
	)

	if err != nil {
		return nil, err
	}

	if existing != nil {
		return existing, nil
	}

	return g.CreateFolder(name, parentID)
}
