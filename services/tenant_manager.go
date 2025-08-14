package services

import (
	"fmt"
	"sync"

	"sob-test/models"
)

type TenantManager struct {
	mu      sync.RWMutex
	tenants map[string]*models.TenantRuntime
}

func NewTenantManager() *TenantManager {
	return &TenantManager{tenants: make(map[string]*models.TenantRuntime)}
}

func (tm *TenantManager) Add(rt *models.TenantRuntime) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	if _, ok := tm.tenants[rt.ID]; ok {
		return fmt.Errorf("tenant already exists")
	}
	tm.tenants[rt.ID] = rt
	return nil
}

func (tm *TenantManager) Get(id string) (*models.TenantRuntime, bool) {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	rt, ok := tm.tenants[id]
	return rt, ok
}

func (tm *TenantManager) Remove(id string) {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	delete(tm.tenants, id)
}

func (tm *TenantManager) ListIDs() []string {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	keys := make([]string, 0, len(tm.tenants))
	for k := range tm.tenants {
		keys = append(keys, k)
	}
	return keys
}

func (tm *TenantManager) StopAll() {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	for _, rt := range tm.tenants {
		close(rt.Control.Stop)
	}
}
