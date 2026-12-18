package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/bootdotdev/learn-file-storage-s3-golang-starter/internal/auth"
	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerUploadThumbnail(w http.ResponseWriter, r *http.Request) {
	videoIDString := r.PathValue("videoID")
	videoID, err := uuid.Parse(videoIDString)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID", err)
		return
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't find JWT", err)
		return
	}

	userID, err := auth.ValidateJWT(token, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't validate JWT", err)
		return
	}

	fmt.Println("uploading thumbnail for video", videoID, "by user", userID)

	// TODO: implement the upload here
	dbVideo, err := cfg.db.GetVideo(videoID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "Video not found", err)
		return
	} else if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error fetching video", err)
		return
	} else if dbVideo.UserID != userID {
		respondWithError(w, http.StatusUnauthorized, "You don't own this video", err)
		return
	}

	const maxMemory = 10 << 20

	err = r.ParseMultipartForm(maxMemory)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error parsing multipartform", err)
		return
	}

	multipartFile, multipartFileHeader, err := r.FormFile("thumbnail")
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Error parsing form on thumbnails", err)
		return
	}
	defer multipartFile.Close()

	contentType, _, err := mime.ParseMediaType(multipartFileHeader.Header.Get("Content-Type"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Error parsing content type", err)
		return
	}
	if contentType != "image/jpeg" && contentType != "image/png" {
		respondWithError(w, http.StatusBadRequest, "Invalid content type", err)
		return
	}

	contentTypeParts := strings.Split(contentType, "/")
	if len(contentTypeParts) != 2 {
		respondWithError(w, http.StatusBadRequest, "Invalid content type", err)
		return
	}

	fileExtension := contentTypeParts[1]

	cyrptoRandBytes := make([]byte, 16)
	_, err = rand.Read(cyrptoRandBytes)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error generating random bytes", err)
		return
	}

	base64Encoded := base64.RawURLEncoding.EncodeToString(cyrptoRandBytes)

	videoFileName := fmt.Sprintf("%s.%s", base64Encoded, fileExtension)

	videoFilePath := filepath.Join(cfg.assetsRoot, videoFileName)

	videoFile, err := os.Create(videoFilePath)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error creating video file", err)
		return
	}
	defer videoFile.Close()

	_, err = io.Copy(videoFile, multipartFile)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error copying video file", err)
		return
	}

	thumbnailURL := fmt.Sprintf("http://localhost:%s/assets/%s", cfg.port, videoFileName)

	dbVideo.ThumbnailURL = &thumbnailURL

	err = cfg.db.UpdateVideo(dbVideo)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error updating video thumbnail", err)
		return
	}

	respondWithJSON(w, http.StatusOK, dbVideo)
}
