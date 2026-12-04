package editor

// Prototype - шаблон объекта для редактора
// Хранит:
//   - имя для кнопки (Tag)
//   - функцию создания нового экземпляра
type Prototype struct {
	Name   string
	Create func(x, y float64) Drawable // создаёт новый объект в позиции
}

// Clone - создаёт новый экземпляр объекта в позиции (x, y)
func (p *Prototype) Clone(x, y float64) Drawable {
	return p.Create(x, y)
}

//=========================================================================
//Кисточка
//========================================================================

// Brush - текущий инструмент рисования
type Brush struct {
	// Текущий прототип (nil = ничего не выбрано)
	Current *Prototype

	// Список всех доступных прототипов
	Prototypes []*Prototype
}

func NewBrush() *Brush {
	return &Brush{
		Prototypes: make([]*Prototype, 0),
	}
}

// Register - добавляет прототип в список
func (b *Brush) Register(name string, create func(x, y float64) Drawable) {
	b.Prototypes = append(b.Prototypes, &Prototype{
		Name:   name,
		Create: create,
	})
}

// Select - выбирает прототип по имени
func (b *Brush) Select(name string) {
	for _, p := range b.Prototypes {
		if p.Name == name {
			b.Current = p
			return
		}
	}
}

func (b *Brush) Remow(name string) {
	for i := 0; i < len(b.Prototypes); i++ {
		p := b.Prototypes[i]
		if p.Name == name {
			b.Prototypes = append(b.Prototypes[:i], b.Prototypes[i+1:]...)
		}
	}
}

// Place - ставит объект в позицию (если выбрана кисть)
// Возвращает новый объект или nil
func (b *Brush) Place(x, y float64) Drawable {
	if b.Current == nil {
		return nil
	}
	return b.Current.Clone(x, y)
}
