package storage

import (
	"goprobe/internal/core"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"log"
)

type Database struct {
	db *gorm.DB
}

func New() *Database {
	db, err := gorm.Open(sqlite.Open("goprobe.db"), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto Migrate
	err = db.AutoMigrate(&core.Task{}, &core.TaskResult{}, &WorkerNode{})
	if err != nil {
		log.Fatalf("Migration failed: %v", err)
	}

	return &Database{db: db}
}

// WorkerNode for DB persistence
type WorkerNode struct {
	Address  string `gorm:"primaryKey"`
	LastSeen int64
}

func (d *Database) SaveTask(t *core.Task) error {
	return d.db.Save(t).Error
}

func (d *Database) GetTask(id string) (*core.Task, error) {
	var t core.Task
	err := d.db.First(&t, "id = ?", id).Error
	return &t, err
}

func (d *Database) SaveResult(r *core.TaskResult) error {
	return d.db.Create(r).Error
}

func (d *Database) RegisterWorker(address string, lastSeen int64) error {
	node := WorkerNode{Address: address, LastSeen: lastSeen}
	return d.db.Save(&node).Error
}

func (d *Database) GetWorkers() ([]WorkerNode, error) {
	var workers []WorkerNode
	err := d.db.Find(&workers).Error
	return workers, err
}
