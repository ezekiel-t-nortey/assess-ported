//Refactored
/*func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// --------------------------------------------------
	// Application data directory
	// --------------------------------------------------

	dataDir, err := appDataDirectory()
	if err != nil {
		log.Fatal(err)
	}

	// --------------------------------------------------
	// Store
	// --------------------------------------------------

	appStore, err := store.New(dataDir)
	if err != nil {
		log.Fatal(err)
	}

	a.Store = appStore

	// --------------------------------------------------
	// Database
	// --------------------------------------------------

	db, err := database.New(
		filepath.Join(
			dataDir,
			"database",
		),
	)
	if err != nil {
		log.Fatal(err)
	}

	a.DB = db

	// --------------------------------------------------
	// Migrations
	// --------------------------------------------------

	if err := database.RunMigrations(db.DB); err != nil {
		log.Fatal(err)
	}

	// --------------------------------------------------
	// Container
	// --------------------------------------------------

	appContainer, err := container.New(
		ctx,
		appStore,
		db,
	)
	if err != nil {
		log.Fatal(err)
	}

	a.Container = appContainer

	// --------------------------------------------------
	// API
	// --------------------------------------------------

	a.API = api.NewAssessAPI(
		appContainer,
	)

	log.Println("Assess application initialized")
}*/

package main

import (
	"assess/api"
	"assess/internal/container"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"log"
	"mime"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//	type App struct {
//		ctx       context.Context
//		Container *container.Container
//		AssessAPI *api.AssessAPI
//	}
type App struct {
	ctx       context.Context
	dataDir   string
	Container *container.Container
	AssessAPI *api.AssessAPI
}

// func NewApp() *App {
// 	return &App{}
// }

// func NewApp() (*App, error) {

// 	ctx := context.Background()

// 	dataDir, err := appDataDirectory()
// 	if err != nil {
// 		return nil, err
// 	}

// 	c, err := container.New(ctx, dataDir)
// 	if err != nil {
// 		return nil, err
// 	}

// 	app := &App{
// 		ctx:       ctx,
// 		Container: c,
// 	}

// 	app.AssessAPI = api.NewAssessAPI(c, func(event string, data ...interface{}) {
// 		runtime.EventsEmit(
// 			app.ctx,
// 			event,
// 			data...,
// 		)
// 	})

// 	return app, nil
// }

func NewApp() (*App, error) {
	dataDir, err := appDataDirectory()
	if err != nil {
		return nil, err
	}

	ctx := context.Background()

	c, err := container.New(ctx, dataDir)
	if err != nil {
		return nil, err
	}

	app := &App{
		ctx:       ctx,
		dataDir:   dataDir,
		Container: c,
	}

	app.AssessAPI = api.NewAssessAPI(
		c,
		func(event string, data ...interface{}) {
			runtime.EventsEmit(
				app.ctx,
				event,
				data...,
			)
		},
	)

	return app, nil
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	log.Println("Assess application initialized")
}

func (a *App) shutdown() {
	if a.Container != nil {
		if err := a.Container.Close(); err != nil {
			log.Println(
				"Application shutdown error:",
				err,
			)
		}
	}
}

func appDataDirectory() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(
		dir,
		"Assess",
	), nil
}

func (a *App) OpenFileDialog() (string, error) {
	return runtime.OpenFileDialog(
		a.ctx,
		runtime.OpenDialogOptions{
			Title: "Select Student Excel File",
			Filters: []runtime.FileFilter{
				{
					DisplayName: "Excel Files (*.xlsx;*.xlsm)",
					Pattern:     "*.xlsx;*.xlsm",
				},
			},
		},
	)
}

// SelectSchoolLogo opens the native file picker
// and copies the selected logo into application storage.
func (a *App) SelectSchoolLogo() (string, error) {

	selectedFile, err := runtime.OpenFileDialog(
		a.ctx,
		runtime.OpenDialogOptions{
			Title: "Select School Logo",
			Filters: []runtime.FileFilter{
				{
					DisplayName: "Image Files (*.png;*.jpg;*.jpeg)",
					Pattern:     "*.png;*.jpg;*.jpeg",
				},
			},
		},
	)

	if err != nil {
		return "", err
	}

	// User cancelled the dialog.
	if selectedFile == "" {
		return "", nil
	}

	ext := strings.ToLower(
		filepath.Ext(selectedFile),
	)

	allowedExtensions := map[string]bool{
		".png":  true,
		".jpg":  true,
		".jpeg": true,
	}

	if !allowedExtensions[ext] {
		return "", fmt.Errorf("unsupported logo image format")
	}

	// Create application-managed logo directory.
	logoDir := filepath.Join(
		a.dataDir,
		"assets",
		"logos",
	)

	if err := os.MkdirAll(logoDir, 0755); err != nil {
		return "", err
	}

	// Generate a unique filename.
	destination := filepath.Join(
		logoDir,
		fmt.Sprintf(
			"school-logo-%d%s",
			time.Now().UnixNano(),
			ext,
		),
	)

	source, err := os.Open(selectedFile)
	if err != nil {
		return "", err
	}
	defer source.Close()

	target, err := os.Create(destination)
	if err != nil {
		return "", err
	}

	if _, err := io.Copy(target, source); err != nil {
		target.Close()
		os.Remove(destination)
		return "", err
	}

	if err := target.Close(); err != nil {
		os.Remove(destination)
		return "", err
	}

	return destination, nil
}

func (a *App) GetSchoolLogoDataURL(path string) (string, error) {
	if path == "" {
		return "", nil
	}

	logoDir := filepath.Join(a.dataDir, "assets", "logos")

	// Ensure the requested file is inside the application's logo directory.
	relativePath, err := filepath.Rel(logoDir, filepath.Clean(path))
	if err != nil {
		return "", err
	}

	if relativePath == ".." ||
		strings.HasPrefix(relativePath, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("invalid school logo path")
	}

	imageData, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	contentType := mime.TypeByExtension(filepath.Ext(path))
	if contentType == "" {
		return "", fmt.Errorf("unsupported image format")
	}

	encoded := base64.StdEncoding.EncodeToString(imageData)

	return "data:" + contentType + ";base64," + encoded, nil
}

func (a *App) Greet(name string) string {
	return fmt.Sprintf(
		"Hello %s, It's show time!",
		name,
	)
}

func (a *App) TestApi() string {
	return a.AssessAPI.Test()
}
