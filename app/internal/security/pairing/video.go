package pairing

import (
	"context"
	_ "embed"
)

// Video は自動選択の途中経過を含めず、利用者の指定だけを保存する。
type Video struct {
	Resolution string `json:"resolution"`
	FPS        int    `json:"fps"`
}

//go:embed queries/video.sql
var video string

//go:embed queries/save_video.sql
var saveVideo string

// Video は両端の登録が一致する場合にだけ前回の指定を返す。
func (s Store) Video(ctx context.Context, device Device) (Video, error) {
	key, err := device.PublicKey()
	if err != nil || !device.Bound() {
		return Video{}, ErrKey
	}

	var settings Video
	err = s.DB.QueryRowContext(ctx, video, device.ID, key, device.Binding).Scan(&settings.Resolution, &settings.FPS)

	return settings, err
}

// SaveVideo は登録解除後に遅れて届いた変更を拒否する。
func (s Store) SaveVideo(ctx context.Context, device Device, settings Video) error {
	key, err := device.PublicKey()
	if err != nil || !device.Bound() {
		return ErrKey
	}

	result, err := s.DB.ExecContext(ctx, saveVideo, settings.Resolution, settings.FPS, device.ID, key, device.Binding)
	if err != nil {
		return err
	}

	count, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if count != 1 {
		return ErrKey
	}

	return nil
}
