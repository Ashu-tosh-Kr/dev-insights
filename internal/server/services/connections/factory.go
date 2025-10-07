package connections

type StrategyFactory struct{ strategies map[string]Strategy }

func NewStrategyFactory() *StrategyFactory {
	f := &StrategyFactory{strategies: make(map[string]Strategy)}
	f.Register(NewGitHubStrategy())
	return f
}

func (f *StrategyFactory) Register(s Strategy) { f.strategies[s.ID()] = s }

func (f *StrategyFactory) Get(id string) Strategy { return f.strategies[id] }
