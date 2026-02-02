package datalayer

import (
	"encoding/json"
	"os"
	"path/filepath"
	"src/domain"
	"time"
)

type SaveManager struct {
	saveDir string
}

func NewSaveManager() *SaveManager {
	saveDir := "saves"
	os.MkdirAll(saveDir, 0755)
	return &SaveManager{saveDir: saveDir}
}

func (sm *SaveManager) SaveGame(game *domain.Game, filename string) error {
	saveData := SaveGame{
		Meta: SaveMeta{
			Version:     "1.0",
			Timestamp:   time.Now(),
			SaveName:    filename,
			PlayTimeSec: 0,
		},
		Player: ConvertPlayer(game.Player),
		Level:  ConvertLevel(game.Level),
		GameInfo: GameInfoSave{
			GameState:    game.GameState,
			CurrentLevel: game.LevelNum,
		},
	}

	data, err := json.MarshalIndent(saveData, "", "  ")
	if err != nil {
		return err
	}

	filePath := filepath.Join(sm.saveDir, filename+".json")
	return os.WriteFile(filePath, data, 0644)
}

func (sm *SaveManager) LoadGame(filename string) (*domain.Game, error) {
	filePath := filepath.Join(sm.saveDir, filename+".json")

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var saveData SaveGame
	if err := json.Unmarshal(data, &saveData); err != nil {
		return nil, err
	}

	return saveData.ToDomain(), nil
}
