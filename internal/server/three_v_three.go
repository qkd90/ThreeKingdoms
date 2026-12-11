package server

const (
	threeVThreeTeamSize = 3
	startThree          = "start-3v3"
)

// skills.go 的胜负记录沿用这个名称。
var threeVThreeTeamNames = teamNames

// threeVThree 记录轮次及旧版限时结算的结果。
type threeVThree struct {
	Round    int
	TimedOut bool `json:",omitempty"`
}

type threeVThreeView struct {
	Round    int  `json:"round,omitempty"`
	TimedOut bool `json:"timedOut,omitempty"`
}

// threeVThreeOrder 从 start 出发沿所选方向的座位顺序。沿用官方规则集的用语，逆时针即行动顺序，
// 座位号递增；顺时针为座位号递减。3v3 的群体锦囊可以选方向，濒死救援、改判和连环传导沿逆时针询问。
func threeVThreeOrder(start int, clockwise bool) []int {
	const count = 2 * threeVThreeTeamSize
	order := make([]int, count)
	step := 1
	if clockwise {
		step = -1
	}
	for i := range order {
		order[i] = ((start+i*step)%count + count) % count
	}
	return order
}

// maybeStartThreeVThree 六席都锁定武将后开战，由一号位先出。
func (g *room) maybeStartThreeVThree() bool {
	if g.ThreeVThree == nil || g.Phase != choosing {
		return false
	}
	for i := range g.seatCount() {
		if g.Players[i].ID == 0 || g.Players[i].Role == "" {
			return true
		}
	}
	*g.ThreeVThree = threeVThree{Round: 1}
	g.startGame()
	return true
}

func (g *room) threeVThreeView() *threeVThreeView {
	m := g.ThreeVThree
	return &threeVThreeView{Round: m.Round, TimedOut: g.Phase == finished && m.TimedOut}
}
