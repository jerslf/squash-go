package scoring

type Player struct {
	Name     string
	Score    int
	GamesWon int
}

func NewPlayer(name string) *Player {
	return &Player{Name: name}
}

func (p *Player) AddPoint() {
	p.Score++
}

func (p *Player) RemovePoint() {
	p.Score--
}

func (p *Player) WonGame() {
	p.GamesWon++
}

func (p *Player) ResetScore() {
	p.Score = 0
}

func (p *Player) ResetMatch() {
	p.Score = 0
	p.GamesWon = 0
}
