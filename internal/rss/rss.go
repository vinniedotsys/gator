package rss

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"net/http"
	"io"
)



type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}


func FetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	var result RSSFeed
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		feedURL,
		nil,
	) 
	if err != nil {
		return &result, err
	}
	
	req.Header.Set("User-Agent", "vinniedotsys/gator")

	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return &result, err
	}
	
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if res.StatusCode > 299 {
		return &result, 	fmt.Errorf("HTTP Error: %v", res.StatusCode)
	}
	if err != nil {
		return &result, err
	}

	err = xml.Unmarshal(body, &result)
	if err == nil {
		result.Channel.Title = html.UnescapeString(result.Channel.Title)
		result.Channel.Description = html.UnescapeString(result.Channel.Description)
		for i := range result.Channel.Item {
			result.Channel.Item[i].Title = html.UnescapeString(result.Channel.Item[i].Title)
			result.Channel.Item[i].Description = html.UnescapeString(result.Channel.Item[i].Description)

		}
	}
	return &result, err

}
