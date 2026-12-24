package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"os/exec"
)

func getVideoAspectRatio(filepath string) (string, error) {
	cmd := exec.Command("ffprobe", "-v", "error", "-print_format", "json", "-show_streams", filepath)
	var b bytes.Buffer

	cmd.Stdout = &b

	err := cmd.Run()
	if err != nil {
		return "", err
	}

	type widthAndHeight struct {
		Streams []struct {
			Width  int `json:"width,omitempty"`
			Height int `json:"height,omitempty"`
		} `json:"streams"`
	}

	var dimentions widthAndHeight

	err = json.Unmarshal(b.Bytes(), &dimentions)
	if err != nil {
		return "", err
	}

	if len(dimentions.Streams) <= 0 {
		return "", errors.New("no streams found in video file")
	}

	if dimentions.Streams[0].Width <= 0 || dimentions.Streams[0].Height <= 0 {
		return "", errors.New("invalid video dimensions")
	}

	ratio := float64(dimentions.Streams[0].Width) / float64(dimentions.Streams[0].Height)

	switch {
	case math.Abs(ratio-(16.0/9.0)) <= 0.01:
		return "16:9", nil
	case math.Abs(ratio-(9.0/16.0)) <= 0.01:
		return "9:16", nil
	default:
		return "other", nil
	}
}
