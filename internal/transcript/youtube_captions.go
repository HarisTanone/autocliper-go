package transcript

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
)

type CaptionExtractor struct {
	service *youtube.Service
	config  *oauth2.Config
}

type Caption struct {
	Text      string  `json:"text"`
	StartTime float64 `json:"start_time"`
	Duration  float64 `json:"duration"`
}

type VideoTranscript struct {
	VideoID  string    `json:"video_id"`
	Language string    `json:"language"`
	Captions []Caption `json:"captions"`
}

func NewCaptionExtractor() (*CaptionExtractor, error) {
	config := &oauth2.Config{
		ClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		RedirectURL:  os.Getenv("GOOGLE_REDIRECT_URI"),
		Scopes:       []string{youtube.YoutubeReadonlyScope, youtube.YoutubeForceSslScope},
		Endpoint:     google.Endpoint,
	}

	return &CaptionExtractor{config: config}, nil
}

func (ce *CaptionExtractor) InitService(ctx context.Context) error {
	token, err := ce.getToken()
	if err != nil {
		return fmt.Errorf("failed to get token: %w", err)
	}

	client := ce.config.Client(ctx, token)
	service, err := youtube.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return fmt.Errorf("failed to create YouTube service: %w", err)
	}

	ce.service = service
	return nil
}

func (ce *CaptionExtractor) getToken() (*oauth2.Token, error) {
	tokenFile := "token.json"
	token, err := ce.tokenFromFile(tokenFile)
	if err != nil {
		token, err = ce.getTokenFromWeb()
		if err != nil {
			return nil, err
		}
		ce.saveToken(tokenFile, token)
	}
	return token, nil
}

func (ce *CaptionExtractor) getTokenFromWeb() (*oauth2.Token, error) {
	authURL := ce.config.AuthCodeURL("state-token", oauth2.AccessTypeOffline)
	fmt.Printf("Go to the following link in your browser: \n%v\n", authURL)
	fmt.Print("Enter the authorization code: ")

	var authCode string
	if _, err := fmt.Scan(&authCode); err != nil {
		return nil, fmt.Errorf("unable to read authorization code: %w", err)
	}

	token, err := ce.config.Exchange(context.TODO(), authCode)
	if err != nil {
		return nil, fmt.Errorf("unable to retrieve token from web: %w", err)
	}
	return token, nil
}

func (ce *CaptionExtractor) tokenFromFile(file string) (*oauth2.Token, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	tok := &oauth2.Token{}
	err = json.NewDecoder(f).Decode(tok)
	return tok, err
}

func (ce *CaptionExtractor) saveToken(path string, token *oauth2.Token) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return
	}
	defer f.Close()
	json.NewEncoder(f).Encode(token)
}

func (ce *CaptionExtractor) ExtractCaptions(videoID string) (*VideoTranscript, error) {
	if ce.service == nil {
		return nil, fmt.Errorf("service not initialized")
	}

	// Get available captions
	call := ce.service.Captions.List([]string{"snippet"}, videoID)
	response, err := call.Do()
	if err != nil {
		return nil, fmt.Errorf("failed to list captions: %w", err)
	}

	if len(response.Items) == 0 {
		return nil, fmt.Errorf("no captions available for video %s", videoID)
	}

	// Prefer Indonesian, then English, then first available
	var selectedCaption *youtube.Caption
	for _, caption := range response.Items {
		if caption.Snippet.Language == "id" {
			selectedCaption = caption
			break
		}
	}
	if selectedCaption == nil {
		for _, caption := range response.Items {
			if caption.Snippet.Language == "en" {
				selectedCaption = caption
				break
			}
		}
	}
	if selectedCaption == nil {
		selectedCaption = response.Items[0]
	}

	// Download caption content
	downloadCall := ce.service.Captions.Download(selectedCaption.Id).Tfmt("srt")
	resp, err := downloadCall.Download()
	if err != nil {
		return nil, fmt.Errorf("failed to download caption: %w", err)
	}
	defer resp.Body.Close()

	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read caption content: %w", err)
	}

	captions := ce.parseSRT(string(content))
	
	transcript := &VideoTranscript{
		VideoID:  videoID,
		Language: selectedCaption.Snippet.Language,
		Captions: captions,
	}

	// Save to file
	ce.saveTranscript(videoID, transcript)

	return transcript, nil
}

func (ce *CaptionExtractor) parseSRT(content string) []Caption {
	var captions []Caption
	lines := strings.Split(content, "\n")
	
	for i := 0; i < len(lines); i++ {
		if strings.Contains(lines[i], "-->") {
			timeRange := strings.Split(lines[i], " --> ")
			if len(timeRange) != 2 {
				continue
			}
			
			startTime := ce.parseTime(strings.TrimSpace(timeRange[0]))
			endTime := ce.parseTime(strings.TrimSpace(timeRange[1]))
			duration := endTime - startTime
			
			// Get text (next non-empty lines)
			var text strings.Builder
			for j := i + 1; j < len(lines) && strings.TrimSpace(lines[j]) != ""; j++ {
				if text.Len() > 0 {
					text.WriteString(" ")
				}
				text.WriteString(strings.TrimSpace(lines[j]))
			}
			
			if text.Len() > 0 {
				captions = append(captions, Caption{
					Text:      text.String(),
					StartTime: startTime,
					Duration:  duration,
				})
			}
		}
	}
	
	return captions
}

func (ce *CaptionExtractor) parseTime(timeStr string) float64 {
	// Parse SRT time format: 00:00:20,000
	parts := strings.Split(timeStr, ":")
	if len(parts) != 3 {
		return 0
	}
	
	var hours, minutes float64
	fmt.Sscanf(parts[0], "%f", &hours)
	fmt.Sscanf(parts[1], "%f", &minutes)
	
	secParts := strings.Split(parts[2], ",")
	var seconds, milliseconds float64
	fmt.Sscanf(secParts[0], "%f", &seconds)
	if len(secParts) > 1 {
		fmt.Sscanf(secParts[1], "%f", &milliseconds)
	}
	
	return hours*3600 + minutes*60 + seconds + milliseconds/1000
}

func (ce *CaptionExtractor) saveTranscript(videoID string, transcript *VideoTranscript) error {
	transcriptDir := "./data/transcripts"
	os.MkdirAll(transcriptDir, 0755)
	
	filename := filepath.Join(transcriptDir, fmt.Sprintf("transcript_%s.json", videoID))
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()
	
	return json.NewEncoder(file).Encode(transcript)
}

func (ce *CaptionExtractor) GetCaptionForTimeRange(transcript *VideoTranscript, startTime, endTime float64) string {
	var texts []string
	
	for _, caption := range transcript.Captions {
		captionEnd := caption.StartTime + caption.Duration
		
		// Check if caption overlaps with time range
		if caption.StartTime <= endTime && captionEnd >= startTime {
			texts = append(texts, caption.Text)
		}
	}
	
	return strings.Join(texts, " ")
}