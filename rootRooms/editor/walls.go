package editor

func CreateWall(x, y float64, b *Brush) []Drawable {
	var slice []Drawable
	long := 4
	gorizontal := true

	b.Select("oneWall")

	if gorizontal {
		for i := 0; i < long; i++ {
			slice = append(slice, b.Place(x, y+float64(i*100)))
		}
	} else {
		for i := 0; i < long; i++ {
			slice = append(slice, b.Place(x+float64(i*100), y))
		}
	}

	b.Select("Wall")

	return slice
}
