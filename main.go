package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/zmb3/spotify"
	"golang.org/x/oauth2/clientcredentials"
)

const (
	ceremonyPlaylistId     string = "0BcufchHgTa9SOSekAVlEJ?si=99e28a7397ea467c"
	cocktailHourPlaylistId string = "6KDYe6iazqSzFaiakm2MIc?si=ec348416ddf34e9f"
)

type response struct {
	Status    string    `json:"status,omitempty"`
	Song      song      `json:"song,omitempty"`
	StartTime time.Time `json:"songstarttime,omitempty"`
	Message   string    `json:"message,omitempty"`
}

type song struct {
	Name string `json:"name,omitempty"`
	Time string `json:"time,omitempty"`
}

type SpotifyHandler struct {
	client     spotify.Client
	playlistId string
}

var SpotifyEngine SpotifyHandler = SpotifyHandler{}

func startWebServer() {
	mux := http.NewServeMux()
	mux.HandleFunc("/home", homeHandler)
	mux.HandleFunc("/seek", seekHandler)
	mux.HandleFunc("/playlist", playlistStartHandler)
	log.Println("started web server at :8080")
	log.Println("routes:")
	log.Printf("\t/home\n\t/seek\n\t/playlist")
	http.ListenAndServe(":8080", mux)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello World!"))
}

func seekHandler(w http.ResponseWriter, r *http.Request) {
	queryParams := r.URL.Query()
	start := queryParams.Get("start")
	duration := queryParams.Get("end")
	// tODO: analyze response and send
	_, err := getSongAtTimeInPlaylist(start, duration)
	if err != nil {
		res := response{
			Status:  "failure",
			Message: err.Error(),
		}
		json.NewEncoder(w).Encode(res)
	}
}

func playlistStartHandler(w http.ResponseWriter, r *http.Request) {
	var res response
	queryParams := r.URL.Query()
	songName := queryParams.Get("song")
	startTime := queryParams.Get("start")
	songNameFull, foundTime, err := getPlaylistStartTime(songName, startTime)
	if err != nil {
		res = response{
			Status:  "error",
			Message: err.Error(),
		}
	} else {
		res = response{
			Status:  "success",
			Message: "Start the playlist at " + foundTime + " to hear " + songNameFull + " at " + startTime,
		}
	}

	json.NewEncoder(w).Encode(res)
}

func getSongAtTimeInPlaylist(start, end string) (string, error) {
	tracks := SpotifyEngine.getPlayListTracks()
	totalDurationMs := 0
	cumulativeDurations := make([]int, len(tracks)) // Slice to store cumulative durations

	for i, track := range tracks {
		totalDurationMs += track.Track.Duration
		cumulativeDurations[i] = totalDurationMs
	}

	playListStart := time.Now().UnixMilli()
	futureTime := 5 * time.Minute
	futureTimeMs := futureTime.Milliseconds() + playListStart

	elapsedTime := futureTimeMs - playListStart

	index := sort.Search(len(cumulativeDurations), func(i int) bool {
		return cumulativeDurations[i] > int(elapsedTime)
	})

	if index < len(tracks) {
		song := tracks[index].Track.Name
		startTime := 0
		if index > 0 {
			startTime = cumulativeDurations[index-1]
		}
		positionInSong := elapsedTime - int64(startTime)

		log.Printf("At %d ms, the song playing is '%s' at position %d ms\n", elapsedTime, song, positionInSong)
	} else {
		log.Println("Elapsed time exceeds playlist duration.")
	}
	return "", nil
}

func getPlaylistStartTime(songName string, targetPlayTime string) (string, string, error) {
	targetTime, err := time.Parse("15:04", targetPlayTime)
	if err != nil {
		return "", "", err
	}

	targetTimeMs := targetTime.UnixMilli()

	tracks := SpotifyEngine.getPlayListTracks()
	trackMap := make(map[string]int) // map[songName]startTimeInOrder
	startTime := 0
	for _, track := range tracks {
		trackMap[track.Track.Name] = startTime
		startTime += track.Track.Duration
	}

	var songStartTimeMs int64
	var songNameFull string
	found := false
	for key, value := range trackMap {
		if strings.Contains(strings.ToLower(key), strings.ToLower(songName)) {
			//if strings.Contains(strings.ToLower(songName), strings.ToLower(key)) {
			songStartTimeMs = targetTimeMs - int64(value)
			songNameFull = key
			found = true
			break
		}
	}

	if !found {
		return "", "", fmt.Errorf("song '%s' not found in the playlist", songName)
	}

	playlistStartTime := time.UnixMilli(songStartTimeMs).UTC()
	playlistStartTimeFormatted := playlistStartTime.Format("15:04")

	return songNameFull, playlistStartTimeFormatted, nil
}

func (s *SpotifyHandler) getPlayListTracks() []spotify.PlaylistTrack {
	//playlistID := spotify.ID(cocktailHourPlaylistId)
	playlistID := spotify.ID(ceremonyPlaylistId)
	playlist, err := s.client.GetPlaylist(playlistID)
	if err != nil {
		log.Fatalf("error retrieve playlist data: %v", err)
	}

	log.Println("playlist id:", playlist.ID)
	log.Println("playlist name:", playlist.Name)
	log.Println("playlist description:", playlist.Description)
	log.Println("Playlist tracks:", playlist.Tracks.Tracks)

	return playlist.Tracks.Tracks
}

func initSpotifyEngine() {
	authConfig := &clientcredentials.Config{
		ClientID:     "b7dadb1ff3b4439c861e1424d0d21ef8",
		ClientSecret: "322d24c8189d43f9b0d0d307aa1a295e",
		TokenURL:     spotify.TokenURL,
	}

	accessToken, err := authConfig.Token(context.Background())
	if err != nil {
		log.Fatalf("error retrieve access token: %v", err)
	}

	SpotifyEngine.client = spotify.Authenticator{}.NewClient(accessToken)
}

func main() {
	initSpotifyEngine()
	go startWebServer()
	block := make(chan struct{})
	<-block
}
