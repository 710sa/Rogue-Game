package datalayer

import (
	"encoding/json"
	"fmt"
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
	debugMsg := fmt.Sprintf("=== DEBUG SAVE ===\n")
	debugMsg += fmt.Sprintf("Items count to save: %d\n", len(game.Level.Items))
	for i, item := range game.Level.Items {
		debugMsg += fmt.Sprintf("Item %d type: %T\n", i, item)
	}

	// Записываем в файл отладки
	os.WriteFile("debug_save.log", []byte(debugMsg), 0644)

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

func (sm *SaveManager) ListSaves() ([]string, error) {
	files, err := os.ReadDir(sm.saveDir)
	if err != nil {
		return nil, err
	}

	var saves []string
	for _, file := range files {
		if !file.IsDir() && filepath.Ext(file.Name()) == ".json" {
			saves = append(saves, file.Name()[:len(file.Name())-5])
		}
	}

	return saves, nil
}
