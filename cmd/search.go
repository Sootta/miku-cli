package cmd

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/gookit/color"
	"github.com/spf13/cobra"
	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
)

var searchCmd = &cobra.Command{
	Use:   "search [keyword] [Display count]",
	Short: "YouTubeでミクの楽曲を検索",
	Args:  cobra.MinimumNArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		query := args[0]

		c := color.RGB(57, 197, 187)
		g := color.RGB(145, 145, 145)
		num, err := strconv.ParseInt(args[1], 10, 64)

		if err != nil {
			fmt.Println("表示したい数を入力してください")
		}
		apiKey := os.Getenv("YOUTUBE_API_KEY")
		if apiKey == "" {
			log.Fatal("環境変数 YOUTUBE_API_KEY が未設定です")
		}

		ctx := context.Background()
		service, err := youtube.NewService(ctx, option.WithAPIKey(apiKey))
		if err != nil {
			log.Fatal(err)
		}

		call := service.Search.List([]string{"snippet"}).
			Q(query + " 初音ミク").
			MaxResults(num).
			Type("video")

		resp, err := call.Do()
		if err != nil {
			log.Fatal(err)
		}

		for i, item := range resp.Items {
			fmt.Printf("[%d] ", i+1)
			c.Printf("%s", item.Snippet.Title)
			fmt.Printf(" - ")
			c.Printf("%s", item.Snippet.ChannelTitle)
			fmt.Println("")
			g.Printf("    https://www.youtube.com/watch?v=%s\n", item.Id.VideoId)
			fmt.Println("")
		}
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)
}
