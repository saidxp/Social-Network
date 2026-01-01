package handlers

import (
	"database/sql"
	"net/http"
	"os"
	"path/filepath"
	"social-network/pkg/middleware"
	"social-network/services/media-service/internal/repository"
	"strings"
)

func serveFile(w http.ResponseWriter, r *http.Request, filename string) {
	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "../../uploads"
	}
	fullPath := filepath.Join(uploadDir, filename)
	http.ServeFile(w, r, fullPath)
}

func checkPostAccess(post *repository.PostMeta, userID int) bool {
	if post.GroupID != nil {
		isMember, _ := repository.IsGroupMember(*post.GroupID, userID)
		return isMember
	}
	switch post.Privacy {
	case 0:
		return true
	case 2:
		if post.UserID == userID {
			return true
		}
	case 1:
		if post.UserID == userID {
			return true
		}
		isViewer, _ := repository.IsPostViewer(post.ID, userID)
		if isViewer {
			return true
		}
	}
	return false
}

func ServeMedia(w http.ResponseWriter, r *http.Request) {

	userID, ok := r.Context().Value(middleware.UserIDKey).(int)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/")
	filename := path
	if filename == "" {
		http.Error(w, "File not specified", http.StatusBadRequest)
		return
	}

	if strings.Contains(filename, "..") || strings.Contains(filename, "/") {
		http.Error(w, "Invalid filename", http.StatusBadRequest)
		return
	}

	dbPath := "uploads/" + filename

	post, err := repository.GetPostByImage(dbPath)
	if err == nil {
		if checkPostAccess(post, userID) {
			serveFile(w, r, filename)
			return
		}

	} else if err != sql.ErrNoRows {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	{
		cm, err := repository.GetCommentByImage(dbPath)
		if err == nil {
			post, err := repository.GetPostByID(cm.PostID)
			if err == nil {
				if checkPostAccess(post, userID) {
					serveFile(w, r, filename)
					return
				}
			}
		} else if err != sql.ErrNoRows {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}

	{
		u, err := repository.GetUserByAvatar(dbPath)
		if err == nil {
			_ = u
			serveFile(w, r, filename)
			return
		} else if err != sql.ErrNoRows {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
	http.Error(w, "Not Found", http.StatusNotFound)
}
