package capture

import "image"

// Display はOSの識別子とデスクトップ上の矩形を保持します。
type Display struct {
	ID     uint32
	Bounds image.Rectangle
	Portal Portal
}

type Cursor interface {
	Sample() (image.Point, bool, string, bool)
	Close()
}

type Portal struct {
	Cursor         Cursor
	Desktop        image.Rectangle
	EmbeddedCursor bool
}

// Layout は操作側の選択番号とモニターの対応を保持します。
type Layout []Display

const (
	axisMax = 65535
)

// Point は正規化座標を選択中の画面の両端に合わせます。
func (l Layout) Point(index int, position image.Point) (image.Point, bool) {
	posX, posY := position.X, position.Y
	if index < 0 || index >= len(l) || posX < 0 || posY < 0 || posX > axisMax || posY > axisMax {
		return image.Point{}, false
	}

	r := l[index].Bounds
	if r.Empty() {
		return image.Point{}, false
	}

	return r.Min.Add(image.Pt((posX*(r.Dx()-1)+axisMax/2)/axisMax, (posY*(r.Dy()-1)+axisMax/2)/axisMax)), true
}

// Placement は画面間の移動に使う論理配置。入力は Bounds を基準にする。
func (d Display) Placement() image.Rectangle {
	if !d.Portal.Desktop.Empty() {
		return d.Portal.Desktop
	}

	return d.Bounds
}
