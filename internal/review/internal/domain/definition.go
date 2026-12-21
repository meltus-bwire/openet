package domain

type LocalDefinition struct {
	Executable string   `json:"executable"`
	Arguments  []string `json:"arguments"`
	Format     string   `json:"format"`
	SetupHint  string   `json:"setupHint"`
}

type Definition struct {
	Name           string           `json:"name"`
	Accounts       []string         `json:"accounts"`
	RequestComment string           `json:"requestComment"`
	Local          *LocalDefinition `json:"local"`
}
