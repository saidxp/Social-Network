package repository

import (
	"database/sql"
	"social-network/pkg/database"
)

type PostMeta struct {
	ID      int
	UserID  int
	Privacy int
	GroupID *int
}

type GroupPostMeta struct {
	GroupID int
}

type UserMeta struct {
	ID        int
	IsPrivate int
}

func GetPostByImage(path string) (*PostMeta, error) {
	var p PostMeta
	var groupID sql.NullInt64
	err := database.DB.QueryRow("SELECT id, user_id, privacy, group_id FROM posts WHERE image_path = ?", path).Scan(&p.ID, &p.UserID, &p.Privacy, &groupID)
	if err != nil {
		return nil, err
	}
	if groupID.Valid {
		id := int(groupID.Int64)
		p.GroupID = &id
	}
	return &p, nil
}

func GetGroupPostByImage(path string) (*GroupPostMeta, error) {
	var gp GroupPostMeta

	err := database.DB.QueryRow("SELECT group_id FROM posts WHERE image_path = ? AND group_id IS NOT NULL", path).Scan(&gp.GroupID)
	if err != nil {
		return nil, err
	}
	return &gp, nil
}

type CommentMeta struct {
	PostID int
}

func GetCommentByImage(path string) (*CommentMeta, error) {
	var cm CommentMeta
	err := database.DB.QueryRow("SELECT post_id FROM comments WHERE image_url = ?", path).Scan(&cm.PostID)
	if err != nil {
		return nil, err
	}
	return &cm, nil
}

func GetPostByID(id int) (*PostMeta, error) {
	var p PostMeta
	var groupID sql.NullInt64
	err := database.DB.QueryRow("SELECT id, user_id, privacy, group_id FROM posts WHERE id = ?", id).Scan(&p.ID, &p.UserID, &p.Privacy, &groupID)
	if err != nil {
		return nil, err
	}
	if groupID.Valid {
		id := int(groupID.Int64)
		p.GroupID = &id
	}
	return &p, nil
}

func GetUserByAvatar(path string) (*UserMeta, error) {
	var u UserMeta
	err := database.DB.QueryRow("SELECT id, is_private FROM users WHERE avatar = ?", path).Scan(&u.ID, &u.IsPrivate)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func IsPostViewer(postID, userID int) (bool, error) {
	var exists int
	err := database.DB.QueryRow("SELECT 1 FROM post_viewers WHERE post_id = ? AND user_id = ?", postID, userID).Scan(&exists)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func IsGroupMember(groupID, userID int) (bool, error) {
	var exists int

	err := database.DB.QueryRow("SELECT 1 FROM group_members WHERE group_id = ? AND user_id = ? AND status = 'member'", groupID, userID).Scan(&exists)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
