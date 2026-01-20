package fzf

import "fmt"

type Algorithm string

const (
	AlgorithmV1 Algorithm = "v1"
	AlgorithmV2 Algorithm = "v2"
)

type TiebreakSetting string

const (
	TiebreakLength TiebreakSetting = "length"
	TiebreakBegin  TiebreakSetting = "begin"
	TiebreakEnd    TiebreakSetting = "end"
	TiebreakIndex  TiebreakSetting = "index"
)

type Layout string

const (
	LayoutDefault     Layout = "default"
	LayoutReverse     Layout = "reverse"
	LayoutReverseList Layout = "reverse-list"
)

type BorderStyle string

const (
	BorderRounded    BorderStyle = "rounded"
	BorderSharp      BorderStyle = "sharp"
	BorderHorizontal BorderStyle = "horizontal"
	BorderVertical   BorderStyle = "vertical"
	BorderTop        BorderStyle = "top"
	BorderBottom     BorderStyle = "bottom"
	BorderLeft       BorderStyle = "left"
	BorderRight      BorderStyle = "right"
	BorderNone       BorderStyle = "none"
)

type InfoStyle string

const (
	InfoDefault InfoStyle = "default"
	InfoInline  InfoStyle = "inline"
	InfoHidden  InfoStyle = "hidden"
)

type Options struct {
	Extended                  bool
	MatchExact                bool
	CaseInsensitive           bool
	NormaliseLiterals         bool
	AlgoType                  *Algorithm
	FieldIndexExpressions     *string
	WithFieldIndexExpressions *string
	Delimiter                 *string
	DisableSearch             bool
	SortResults               bool
	ReverseResults            bool
	TiebreakSettings          *TiebreakSetting
	Multi                     bool
	Mouse                     bool
	Keybinds                  *string
	Cycle                     bool
	KeepRight                 bool
	ScrollOffLines            *int
	DisableHorizontalScroll   bool
	FilepathWord              bool
	JumpLabels                *string
	Height                    *string
	MinimumHeight             *string
	Layout                    *Layout
	ReversedLayout            bool
	BorderStyle               *BorderStyle
	OnlyAsciiBorders          bool
	Margin                    *string
	Padding                   *string
	InfoStyle                 *InfoStyle
	HideInfo                  bool
	PromptString              *string
	PointerString             *string
	SelectedString            *string
	Header                    *string
	HeaderLines               *int
	HeaderFirst               bool
	Ansi                      bool
	TabCharacterNumber        *int
	Color                     *string
	BoldOff                   bool
	UseBlackBackground        bool
	HistoryFile               *string
	HistorySize               *int
	Preview                   *string
	PreviewWindowSettings     *string
	Query                     *string
	SelectFirst               bool
	ExitWhenEmpty             bool
	FilterMode                *string
	PrintQuery                bool
	ExpectKeys                *string
	Read0                     bool
	Print0                    bool
	ClearScreen               bool
	Sync                      bool
}

func (o *Options) Build() []string {
	opts := []string{}

	if o.Extended {
		opts = append(opts, "-x")
	} else {
		opts = append(opts, "+x")
	}

	if o.MatchExact {
		opts = append(opts, "-e")
	}

	if o.CaseInsensitive {
		opts = append(opts, "-i")
	} else {
		opts = append(opts, "+i")
	}

	if !o.NormaliseLiterals {
		opts = append(opts, "--literal")
	}

	if o.AlgoType != nil {
		opts = append(opts, fmt.Sprintf("--algo=%s", *o.AlgoType))
	}

	if o.FieldIndexExpressions != nil {
		opts = append(opts, fmt.Sprintf("-n=%s", *o.FieldIndexExpressions))
	}

	if o.WithFieldIndexExpressions != nil {
		opts = append(opts, fmt.Sprintf("--with-nth=%s", *o.WithFieldIndexExpressions))
	}

	if o.Delimiter != nil {
		opts = append(opts, fmt.Sprintf("-d=%s", *o.Delimiter))
	}

	if o.DisableSearch {
		opts = append(opts, "--disabled")
	}

	if !o.SortResults {
		opts = append(opts, "+s")
	}

	if o.ReverseResults {
		opts = append(opts, "--tac")
	}

	if o.TiebreakSettings != nil {
		opts = append(opts, fmt.Sprintf("--tiebreak=%s", *o.TiebreakSettings))
	}

	if o.Multi {
		opts = append(opts, "-m")
	}

	if !o.Mouse {
		opts = append(opts, "--no-mouse")
	}

	if o.Keybinds != nil {
		opts = append(opts, fmt.Sprintf("--bind=%s", *o.Keybinds))
	}

	if o.Cycle {
		opts = append(opts, "--cycle")
	}

	if o.KeepRight {
		opts = append(opts, "--keep-right")
	}

	if o.ScrollOffLines != nil {
		opts = append(opts, fmt.Sprintf("--scroll-off=%d", *o.ScrollOffLines))
	}

	if o.DisableHorizontalScroll {
		opts = append(opts, "--no-hscroll")
	}

	if o.FilepathWord {
		opts = append(opts, "--filepath-word")
	}

	if o.JumpLabels != nil {
		opts = append(opts, fmt.Sprintf("--jump-labels=%s", *o.JumpLabels))
	}

	if o.Height != nil {
		opts = append(opts, fmt.Sprintf("--height=%s", *o.Height))
	}

	if o.MinimumHeight != nil {
		opts = append(opts, fmt.Sprintf("--min-height=%s", *o.MinimumHeight))
	}

	if o.Layout != nil {
		opts = append(opts, fmt.Sprintf("--layout=%s", *o.Layout))
	}

	if o.ReversedLayout {
		opts = append(opts, "--reverse")
	}

	if o.BorderStyle != nil {
		opts = append(opts, fmt.Sprintf("--border=%s", *o.BorderStyle))
	}

	if o.OnlyAsciiBorders {
		opts = append(opts, "--no-unicode")
	}

	if o.Margin != nil {
		opts = append(opts, fmt.Sprintf("--margin=%s", *o.Margin))
	}

	if o.Padding != nil {
		opts = append(opts, fmt.Sprintf("--padding=%s", *o.Padding))
	}

	if o.InfoStyle != nil {
		opts = append(opts, fmt.Sprintf("--info=%s", *o.InfoStyle))
	}

	if o.HideInfo {
		opts = append(opts, "--no-info")
	}

	if o.PromptString != nil {
		opts = append(opts, fmt.Sprintf("--prompt=%s", *o.PromptString))
	}

	if o.PointerString != nil {
		opts = append(opts, fmt.Sprintf("--pointer=%s", *o.PointerString))
	}

	if o.SelectedString != nil {
		opts = append(opts, fmt.Sprintf("--selected=%s", *o.SelectedString))
	}

	if o.Header != nil {
		opts = append(opts, fmt.Sprintf("--header=%s", *o.Header))
	}

	if o.HeaderLines != nil {
		opts = append(opts, fmt.Sprintf("--header-lines=%d", *o.HeaderLines))
	}

	if o.HeaderFirst {
		opts = append(opts, "--header-first")
	}

	if o.Ansi {
		opts = append(opts, "--ansi")
	}

	if o.TabCharacterNumber != nil {
		opts = append(opts, fmt.Sprintf("--tabstop=%d", *o.TabCharacterNumber))
	}

	if o.Color != nil {
		opts = append(opts, fmt.Sprintf("--color=%s", *o.Color))
	}

	if o.BoldOff {
		opts = append(opts, "--no-bold")
	}

	if o.UseBlackBackground {
		opts = append(opts, "--black")
	}

	if o.HistoryFile != nil {
		opts = append(opts, fmt.Sprintf("--history-file=%s", *o.HistoryFile))
	}

	if o.HistorySize != nil {
		opts = append(opts, fmt.Sprintf("--history-size=%d", *o.HistorySize))
	}

	if o.Preview != nil {
		opts = append(opts, fmt.Sprintf("--preview=%s", *o.Preview))
	}

	if o.PreviewWindowSettings != nil {
		opts = append(opts, fmt.Sprintf("--preview-window=%s", *o.PreviewWindowSettings))
	}

	if o.Query != nil {
		opts = append(opts, fmt.Sprintf("--query=%s", *o.Query))
	}

	if o.SelectFirst {
		opts = append(opts, "-1")
	}

	if o.ExitWhenEmpty {
		opts = append(opts, "-0")
	}

	if o.FilterMode != nil {
		opts = append(opts, fmt.Sprintf("--filter=%s", *o.FilterMode))
	}

	if o.PrintQuery {
		opts = append(opts, "--print-query")
	}

	if o.ExpectKeys != nil {
		opts = append(opts, fmt.Sprintf("--expect=%s", *o.ExpectKeys))
	}

	if o.Read0 {
		opts = append(opts, "--read0")
	}

	if o.Print0 {
		opts = append(opts, "--print0")
	}

	if !o.ClearScreen {
		opts = append(opts, "--no-clear")
	}

	if o.Sync {
		opts = append(opts, "--sync")
	}

	return opts
}
