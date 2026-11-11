package pet

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

type Service struct {
	dir string
	now func() time.Time
}

func NewService(dir string) *Service { return &Service{dir: dir, now: time.Now} }

func (s *Service) withRecord(action string) (*Snapshot, *Interaction, error) {
	return s.transaction(action, nil)
}

func (s *Service) transaction(action string, update func(*Record, time.Time) (bool, error)) (*Snapshot, *Interaction, error) {
	if err := os.MkdirAll(s.dir, 0700); err != nil {
		return nil, nil, err
	}
	// Main window, pet window and standalone tools run as separate processes.
	// An OS lock keeps read/modify/write atomic and is released even on a crash.
	unlock, err := lockStore(filepath.Join(s.dir, "pet_attributes.lock"))
	if err != nil {
		return nil, nil, fmt.Errorf("宠物存档暂时忙，请稍后再试: %w", err)
	}
	defer unlock()
	now := s.now()
	path := filepath.Join(s.dir, "pet_attributes.json")
	record := newRecord(now)
	file, err := os.Open(path)
	missing := errors.Is(err, os.ErrNotExist)
	if err != nil && !missing {
		return nil, nil, fmt.Errorf("读取宠物存档失败: %w", err)
	}
	if !missing {
		data, readErr := io.ReadAll(io.LimitReader(file, 64*1024+1))
		file.Close()
		if readErr != nil {
			return nil, nil, readErr
		}
		if len(data) > 64*1024 {
			return nil, nil, errors.New("宠物存档过大，请检查本地存档")
		}
		record = Record{}
		if err := json.Unmarshal(data, &record); err != nil {
			return nil, nil, fmt.Errorf("宠物存档损坏，原文件已保留: %w", err)
		}
		if record.Version != 1 || record.CreatedAt <= 0 || record.UpdatedAt <= 0 {
			return nil, nil, errors.New("宠物存档版本或时间无效，原文件已保留")
		}
	}
	changed := initializeCompanion(&record, now)
	record = project(record, now)
	if expireLifeEvent(&record, now) {
		changed = true
	}
	if recordMilestones(&record, now) {
		changed = true
	}
	var result *Interaction
	if action != "" {
		accepted, message, animation, err := applyInteraction(&record, action, now)
		if err != nil {
			return nil, nil, err
		}
		result = &Interaction{Accepted: accepted, Message: message, Animation: animation}
	}
	if update != nil {
		updated, err := update(&record, now)
		if err != nil {
			return nil, nil, err
		}
		changed = changed || updated
	}
	// Routine reads and rejected care do not write. Upgrades, new milestones,
	// settings and claimed reminders are persisted with the projected attributes.
	if missing || changed || (result != nil && result.Accepted) {
		if err := s.save(path, record); err != nil {
			return nil, nil, fmt.Errorf("保存宠物属性失败: %w", err)
		}
	}
	view := snapshot(record, now)
	if result != nil {
		result.Attributes = view
	}
	return view, result, nil
}

func (s *Service) save(path string, record Record) error {
	data, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(s.dir, "pet-attributes-*.tmp")
	if err != nil {
		return err
	}
	temp := file.Name()
	defer os.Remove(temp)
	if _, err = file.Write(data); err != nil {
		file.Close()
		return err
	}
	if err = file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	return os.Rename(temp, path)
}

func (s *Service) Get() (*Snapshot, error) {
	view, _, err := s.withRecord("")
	return view, err
}

func (s *Service) Interact(action string) (*Interaction, error) {
	if action == "" {
		return nil, errors.New("请选择一种宠物互动")
	}
	_, result, err := s.withRecord(action)
	return result, err
}
