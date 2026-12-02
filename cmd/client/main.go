package main

import (
	"context"
	"fmt"
	"io"
	"log"
	mediapb "media-service/proto"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

func main() {
	conn, err := grpc.NewClient("127.0.0.1:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	client := mediapb.NewMediaServiceClient(conn)

	fmt.Println("=== Media Processing Service CLI Client ===")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	submitResp, err := client.SubmitJob(ctx, &mediapb.ProcessMediaRequest{
		ClientId:     "cli-operator-01",
		Filename:     "input_video.mov",
		TargetFormat: mediapb.MediaFormat_MEDIA_FORMAT_MP4,
		QualityLevel: 85,
	})
	if err != nil {
		log.Fatalf("SubmitJob failed: %v", err)
	}

	fmt.Println("[Step 1] Job created successfully:")
	fmt.Printf("  - Job ID:       %s\n", submitResp.GetJobId())
	fmt.Printf("  - InitialState: %s\n", submitResp.GetStatus())
	fmt.Printf("  - CreatedAt:    %s\n", time.Unix(submitResp.GetCreatedAt(), 0).Format(time.RFC3339))

	fmt.Println("\n[Step 2] Subscribing to Server Streaming: TrackProgress...")
	stream, err := client.TrackProgress(ctx, &mediapb.GetJobStatusRequest{
		JobId: submitResp.GetJobId(),
	})
	if err != nil {
		log.Fatalf("TrackProgress failed: %v", err)
	}

	for {
		update, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatalf("Stream error: %v", err)
		}
		fmt.Printf("  [%d%%] %s (completed=%v)\n", update.GetProgressPercent(), update.GetCurrentStage(), update.GetIsCompleted())
	}

	fmt.Println("\n[Step 3] Checking final job status via GetJobStatus...")
	statusResp, err := client.GetJobStatus(ctx, &mediapb.GetJobStatusRequest{
		JobId: submitResp.GetJobId(),
	})
	if err != nil {
		log.Fatalf("GetJobStatus failed: %v", err)
	}
	fmt.Printf("  - Status:      %s\n", statusResp.GetStatus())
	fmt.Printf("  - Progress:    %d%%\n", statusResp.GetProgressPercent())
	fmt.Printf("  - CompletedAt: %s\n", time.Unix(statusResp.GetCompletedAt(), 0).Format(time.RFC3339))

	fmt.Println("\n[Step 4] Testing NotFound error with non-existent UUID...")
	_, err = client.GetJobStatus(ctx, &mediapb.GetJobStatusRequest{
		JobId: "00000000-0000-0000-0000-000000000000",
	})
	if err != nil {
		st, _ := status.FromError(err)
		fmt.Printf("  - Code: %s | Message: %s\n", st.Code(), st.Message())
	}
}
