package main

/*func generatePresignedURL(s3Client *s3.Client, bucket, key string, expireTime time.Duration, ctx context.Context) (string, error) {

	presignedClient := s3.NewPresignClient(s3Client)

	presignedHTTPRequest, err := presignedClient.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: &bucket,
		Key:    &key,
	}, s3.WithPresignExpires(expireTime))
	if err != nil {
		return "", fmt.Errorf("Error couldnt presign object: %w", err)
	}

	return presignedHTTPRequest.URL, nil
}

func (cfg *apiConfig) dbVideoToSignedVideo(video database.Video, ctx context.Context) (database.Video, error) {

	if video.VideoURL == nil {
		return video, nil
	}

	splitVideoURL := strings.Split(*video.VideoURL, ",")
	if len(splitVideoURL) != 2 {
		return database.Video{}, fmt.Errorf("Invalid video URL format")
	}

	presignedURL, err := generatePresignedURL(cfg.s3Client, splitVideoURL[0], splitVideoURL[1], 15*time.Minute, ctx)
	if err != nil {
		return database.Video{}, fmt.Errorf("Error generating presigned URL: %w", err)
	}

	video.VideoURL = &presignedURL

	return video, nil
}
*/
