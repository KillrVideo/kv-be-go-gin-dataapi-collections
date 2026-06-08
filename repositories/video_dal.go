package repositories

import (
	"context"
	"fmt"
	"killrvideo/go-backend-astra-dataapi/models"
	"time"

	astradb "github.com/datastax/astra-db-go/astra"
	"github.com/datastax/astra-db-go/astra/filter"
	"github.com/datastax/astra-db-go/astra/options"
	"github.com/datastax/astra-db-go/astra/sort"
	"github.com/datastax/astra-db-go/astra/update"
)

type VideoDAL struct {
	DB  *astradb.Db
	Ctx context.Context
}

func NewVideoDAL(db *astradb.Db, ctx context.Context) *VideoDAL {
	return &VideoDAL{
		DB:  db,
		Ctx: ctx,
	}
}

func (r *VideoDAL) GetVideo(id string) (*models.Video, error) {
	collection := r.DB.Collection("videos")

	video := &models.Video{}
	projection := map[string]any{"$vector": true}
	err1 := collection.FindOne(r.Ctx, filter.Eq("videoid", id),
		options.CollectionFindOne().SetProjection(projection)).
		Decode(&video)
	if err1 != nil {
		return nil, fmt.Errorf("query1 has failed: %w", err1)
	}

	//var videoRaw json.RawMessage
	//err2 := collection.FindOne(r.Ctx, filter.Eq("videoid", id)).Decode(&videoRaw)
	//if err2 == nil {
	//	fmt.Println("JSON: ", videoRaw)
	//}

	if video == nil {
		return nil, fmt.Errorf("video not found")
	}

	return video, nil
}

func (r *VideoDAL) SaveVideo(video models.Video) error {
	collection := r.DB.Collection("videos")

	_, err := collection.InsertOne(r.Ctx, video)
	if err != nil {
		return err
	}

	return nil
}

func (r *VideoDAL) UpdateYoutubeId(videoid string, youtubeId string) error {
	collection := r.DB.Collection("videos")

	_, err := collection.UpdateOne(r.Ctx, filter.Eq("videoid", videoid),
		update.Coll().Set("youtube_id", youtubeId))
	if err != nil {
		return err
	}

	return nil
}

func (r *VideoDAL) UpdateVideoView(videoid string, views int) error {
	collection := r.DB.Collection("videos")

	_, err := collection.UpdateOne(r.Ctx, filter.Eq("videoid", videoid),
		update.Coll().Set("views", views))
	if err != nil {
		return err
	}

	return nil
}

func (r *VideoDAL) GetLatestVideosToday(day time.Time, limit int) (*[]models.Video, error) {
	collection := r.DB.Collection("videos")

	cursor := collection.Find(filter.Gte("added_date", day),
		options.CollectionFind().
			SetSort(sort.Desc("added_date")).
			SetLimit(limit))
	defer cursor.Close()

	var videos []models.Video

	for cursor.Next(r.Ctx) {
		var video models.Video
		if err1 := cursor.Decode(&video); err1 == nil {
			// if a video errors out while decoding, just skip it
			videos = append(videos, video)
		}
	}

	return &videos, nil
}

func (r *VideoDAL) GetLatestVideos(limit int) (*[]models.Video, error) {
	collection := r.DB.Collection("videos")

	cursor := collection.Find(filter.Filter{},
		options.CollectionFind().
			SetSort(sort.Desc("added_date")).
			SetLimit(limit))
	defer cursor.Close()

	var videos []models.Video
	//var videos json.RawMessage

	for cursor.Next(r.Ctx) {
		var video models.Video
		if err1 := cursor.Decode(&video); err1 == nil {
			// if a video errors out while decoding, just skip it
			videos = append(videos, video)
		}
	}

	return &videos, nil
}

func (r *VideoDAL) GetVideosByVector(vector [384]float32, limit int) (*[]models.Video, error) {
	collection := r.DB.Collection("videos")
	//projection := map[string]any{"$vector": false}
	cursor := collection.Find(filter.F{},
		options.CollectionFind().
			SetSort(sort.Vector(vector)).
			//		SetProjection(projection).
			SetLimit(limit))
	defer cursor.Close()

	var videos []models.Video

	for cursor.Next(r.Ctx) {
		var video models.Video
		if err1 := cursor.Decode(&video); err1 == nil {
			// if a video errors out while decoding, just skip it
			videos = append(videos, video)
		}
	}

	return &videos, nil
}
