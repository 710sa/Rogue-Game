package datalayer

import (
	"encoding/json"
	"os"
	"sort"
	"src/domain"
)

type HighScoreManager struct {
	filePath string
}

func NewHighScoreManager() *HighScoreManager {
	return &HighScoreManager{
		filePath: "saves/highscores.json",
	}
}

func (mgr *HighScoreManager) SaveFinalStats(game *domain.Game) error {
	if game.Player == nil || game.Player.Stats == nil {
		return nil
	}

	finalStats := ConvertStats(game.Player.Stats)

	allStats, err := mgr.loadAllStats()
	if err != nil {
		allStats = []StatsSave{}
	}

	allStats = append(allStats, finalStats)

	sort.Slice(allStats, func(i, j int) bool {
		return allStats[i].Gold > allStats[j].Gold
	})

	if len(allStats) > 10 {
		allStats = allStats[:10]
	}

	return mgr.saveAllStats(allStats)
}

func (mgr *HighScoreManager) GetTopStats(limit int) ([]StatsSave, error) {
	allStats, err := mgr.loadAllStats()
	if err != nil {
		return nil, err
	}

	if limit > len(allStats) {
		limit = len(allStats)
	}

	return allStats[:limit], nil
}

func (mgr *HighScoreManager) loadAllStats() ([]StatsSave, error) {
	if _, err := os.Stat(mgr.filePath); os.IsNotExist(err) {
		return []StatsSave{}, nil
	}

	data, err := os.ReadFile(mgr.filePath)
	if err != nil {
		return nil, err
	}

	var stats []StatsSave
	if err := json.Unmarshal(data, &stats); err != nil {
		return nil, err
	}

	return stats, nil
}

func (mgr *HighScoreManager) saveAllStats(stats []StatsSave) error {
	data, err := json.MarshalIndent(stats, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(mgr.filePath, data, 0644)
}
