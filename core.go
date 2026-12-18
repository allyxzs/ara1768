package main

import "math"

// Go/board-games core: area score with komi, win rate, Elo expectation.
type Input struct {
	BoardSize   float64 `json:"board_size"`
	BlackStones float64 `json:"black_stones"`
	WhiteStones float64 `json:"white_stones"`
	Komi        float64 `json:"komi"`
	Games       float64 `json:"games"`
	Wins        float64 `json:"wins"`
	MyRating    float64 `json:"my_rating"`
	OppRating   float64 `json:"opp_rating"`
}

func demoInput() Input {
	return Input{BoardSize: 19, BlackStones: 142, WhiteStones: 138, Komi: 6.5, Games: 24, Wins: 14, MyRating: 1520, OppRating: 1580}
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

type Metric struct {
	K string `json:"k"`
	V string `json:"v"`
}
type Report struct {
	Metrics []Metric `json:"metrics"`
	Rows    []Metric `json:"rows"`
	Hero    struct {
		Values []float64 `json:"values"`
		Labels []string  `json:"labels"`
	} `json:"hero"`
	Diff           float64 `json:"diff"`
	WinRate        float64 `json:"win_rate"`
	Expected       float64 `json:"expected"`
	RatingDelta    float64 `json:"rating_delta"`
	Winner         string  `json:"winner"`
	Recommendation string  `json:"recommendation"`
}

func analyze(in Input) Report {
	board := in.BoardSize
	if board != 9 && board != 13 && board != 19 {
		board = 19
	}
	black := clamp(in.BlackStones, 0, board*board)
	white := clamp(in.WhiteStones, 0, board*board)
	komi := clamp(in.Komi, 0, 20)
	games := clamp(in.Games, 0, 10000)
	wins := clamp(in.Wins, 0, games)
	diff := black - (white + komi)
	winRate := 0.0
	if games > 0 {
		winRate = wins / games * 100
	}
	expected := 1 / (1 + math.Pow(10, -(in.MyRating-in.OppRating)/400)) * 100
	delta := 32 * games * (winRate - expected) / 100
	winner := "Draw (jigo)"
	if diff > 0 {
		winner = "Black"
	} else if diff < 0 {
		winner = "White"
	}
	rec := "white_ahead"
	switch {
	case math.Abs(diff) <= 3:
		rec = "close_game"
	case diff > 3:
		rec = "black_ahead"
	case diff < -15:
		rec = "study_endgame"
	}
	var rep Report
	rep.Diff, rep.WinRate, rep.Expected, rep.RatingDelta = diff, winRate, expected, delta
	rep.Winner, rep.Recommendation = winner, rec
	rep.Metrics = []Metric{
		{"score_diff", fnum(diff)}, {"winrate", fnum(math.Round(winRate)) + "%"},
		{"expected", fnum(math.Round(expected)) + "%"}, {"rating_delta", signed(delta)},
	}
	winnerText := winner
	if diff != 0 {
		winnerText = winner + " by " + fnum(math.Abs(diff))
	}
	rep.Rows = []Metric{
		{"black_area", fnum(black)}, {"white_area", fnum(white + komi)},
		{"winner", winnerText}, {"board_points", fnum(board * board)},
		{"recommendation", "@rec_" + rec},
	}
	rep.Hero.Values = []float64{black, white}
	rep.Hero.Labels = []string{"Black", "White"}
	return rep
}
