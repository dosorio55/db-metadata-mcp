package registry

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"db-metadata-mcp/internal/metadata"
	"db-metadata-mcp/internal/store"
)

type DatabaseRegistry struct {
	store   store.DatabaseStore
	factory RepositoryFactory
	mu      sync.RWMutex
	mounted map[string]MountedRepository
	status  map[string]MountStatus
}

var redactedConnectionURLPattern = regexp.MustCompile(`postgres(?:ql)?://[^\s'"<>]+`)

func NewDatabaseRegistry(store store.DatabaseStore, factory RepositoryFactory) (*DatabaseRegistry, error) {
	if store == nil {
		return nil, fmt.Errorf("database store is required")
	}
	if factory == nil {
		return nil, fmt.Errorf("repository factory is required")
	}

	return &DatabaseRegistry{
		store:   store,
		factory: factory,
		mounted: make(map[string]MountedRepository),
		status:  make(map[string]MountStatus),
	}, nil
}

func (r *DatabaseRegistry) ListRegistered(ctx context.Context) (metadata.ListRegisteredDatabasesResponse, error) {
	records, err := r.store.List(ctx)
	if err != nil {
		return metadata.ListRegisteredDatabasesResponse{}, fmt.Errorf("list registered databases from store: %w", err)
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	databases := make([]metadata.DatabaseSummary, 0, len(records))
	for _, record := range records {
		if record.Hidden {
			continue
		}
		databases = append(databases, summaryFromRecord(record, r.status[record.ID]))
	}

	return metadata.ListRegisteredDatabasesResponse{Databases: databases}, nil
}

func (r *DatabaseRegistry) ListMounted(ctx context.Context) (metadata.ListMountedDatabasesResponse, error) {
	records, err := r.store.List(ctx)
	if err != nil {
		return metadata.ListMountedDatabasesResponse{}, fmt.Errorf("list mounted databases from store: %w", err)
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	databases := make([]metadata.DatabaseSummary, 0)
	for _, record := range records {
		status, ok := r.status[record.ID]
		if !ok || !status.Mounted {
			continue
		}
		databases = append(databases, summaryFromRecord(record, status))
	}

	return metadata.ListMountedDatabasesResponse{Databases: databases}, nil
}

func (r *DatabaseRegistry) Mount(ctx context.Context, dbID string) (MountStatus, error) {
	dbID = strings.TrimSpace(dbID)
	if dbID == "" {
		return MountStatus{}, fmt.Errorf("db_id is required")
	}

	record, err := r.store.Get(ctx, dbID)
	if err != nil {
		return MountStatus{DBID: dbID}, err
	}
	if !record.Enabled {
		err := fmt.Errorf("registered database %q is disabled", dbID)
		return r.recordMountState(dbID, false, err.Error()), err
	}

	r.mu.RLock()
	_, alreadyMounted := r.mounted[dbID]
	r.mu.RUnlock()
	if alreadyMounted {
		return r.recordMountState(dbID, true, ""), nil
	}

	mounted, err := r.factory.Open(ctx, record)
	if err != nil {
		err = sanitizeMountError(record, err)
		return r.recordMountState(dbID, false, err.Error()), err
	}
	if mounted.Repository == nil {
		closeMountedRepository(mounted)
		err := fmt.Errorf("registered database %q opened without a repository", dbID)
		return r.recordMountState(dbID, false, err.Error()), err
	}
	if mounted.Close == nil {
		mounted.Close = func() {}
	}

	r.mu.Lock()
	if _, ok := r.mounted[dbID]; ok {
		status := r.status[dbID]
		r.mu.Unlock()
		closeMountedRepository(mounted)
		if !status.LastChecked.IsZero() {
			return status, nil
		}
		return r.recordMountState(dbID, true, ""), nil
	}

	status := MountStatus{
		DBID:        dbID,
		Mounted:     true,
		LastChecked: time.Now().UTC(),
	}
	r.mounted[dbID] = mounted
	r.status[dbID] = status
	r.mu.Unlock()

	return status, nil
}

func (r *DatabaseRegistry) Unmount(ctx context.Context, dbID string) (MountStatus, error) {
	dbID = strings.TrimSpace(dbID)
	if dbID == "" {
		return MountStatus{}, fmt.Errorf("db_id is required")
	}

	r.mu.Lock()
	if mounted, ok := r.mounted[dbID]; ok {
		delete(r.mounted, dbID)
		status := MountStatus{
			DBID:        dbID,
			Mounted:     false,
			LastChecked: time.Now().UTC(),
		}
		r.status[dbID] = status
		r.mu.Unlock()
		closeMountedRepository(mounted)
		return status, nil
	}

	if status, ok := r.status[dbID]; ok {
		status.Mounted = false
		status.LastChecked = time.Now().UTC()
		r.status[dbID] = status
		r.mu.Unlock()
		return status, nil
	}
	r.mu.Unlock()

	if _, err := r.store.Get(ctx, dbID); err != nil {
		return MountStatus{DBID: dbID}, err
	}

	return r.recordMountState(dbID, false, ""), nil
}

func (r *DatabaseRegistry) MountStartupDatabases(ctx context.Context) error {
	records, err := r.store.List(ctx)
	if err != nil {
		return fmt.Errorf("list startup databases from store: %w", err)
	}

	for _, record := range records {
		if record.Hidden || !record.Enabled || !record.MountOnStartup {
			continue
		}

		if _, err := r.Mount(ctx, record.ID); err != nil {
			continue
		}
	}

	return nil
}

func (r *DatabaseRegistry) Repository(ctx context.Context, dbID string) (MountedRepository, error) {
	dbID = strings.TrimSpace(dbID)
	if dbID == "" {
		return MountedRepository{}, fmt.Errorf("db_id is required")
	}

	r.mu.RLock()
	mounted, ok := r.mounted[dbID]
	status := r.status[dbID]
	r.mu.RUnlock()
	if ok {
		if mounted.Repository == nil {
			return MountedRepository{}, fmt.Errorf("registered database %q is mounted without a repository", dbID)
		}
		return mounted, nil
	}

	record, err := r.store.Get(ctx, dbID)
	if err != nil {
		return MountedRepository{}, err
	}
	if record.Driver != store.DriverPostgres {
		return MountedRepository{}, fmt.Errorf("registered database %q uses unsupported driver %q", dbID, record.Driver)
	}
	if !record.Enabled {
		return MountedRepository{}, fmt.Errorf("registered database %q is disabled", dbID)
	}
	if status.LastError != "" {
		return MountedRepository{}, fmt.Errorf("registered database %q is not mounted: %s", dbID, status.LastError)
	}

	return MountedRepository{}, fmt.Errorf("registered database %q is not mounted; call \"mount_database\" first", dbID)
}

func (r *DatabaseRegistry) Close() error {
	r.mu.Lock()
	mounted := make([]struct {
		record MountedRepository
	}, 0, len(r.mounted))
	for dbID, repository := range r.mounted {
		mounted = append(mounted, struct {
			record MountedRepository
		}{record: repository})
		status := r.status[dbID]
		status.DBID = dbID
		status.Mounted = false
		status.LastChecked = time.Now().UTC()
		r.status[dbID] = status
	}
	r.mounted = make(map[string]MountedRepository)
	r.mu.Unlock()

	for _, repository := range mounted {
		closeMountedRepository(repository.record)
	}

	return nil
}

func (r *DatabaseRegistry) recordMountState(dbID string, mounted bool, lastError string) MountStatus {
	status := MountStatus{
		DBID:        dbID,
		Mounted:     mounted,
		LastError:   lastError,
		LastChecked: time.Now().UTC(),
	}

	r.mu.Lock()
	if !mounted {
		if _, ok := r.mounted[dbID]; ok {
			status = r.status[dbID]
			status.DBID = dbID
			status.Mounted = true
			status.LastError = ""
			status.LastChecked = time.Now().UTC()
		}
	}
	r.status[dbID] = status
	r.mu.Unlock()

	return status
}

func sanitizeMountError(record store.DatabaseRecord, err error) error {
	if err == nil {
		return nil
	}

	message := strings.TrimSpace(err.Error())
	if message == "" {
		message = fmt.Sprintf("mount database %q failed", record.ID)
	}
	if record.ConnectionURL != "" {
		message = strings.ReplaceAll(message, record.ConnectionURL, "[REDACTED]")
	}
	message = redactedConnectionURLPattern.ReplaceAllString(message, "[REDACTED]")

	return fmt.Errorf("%s", message)
}

func summaryFromRecord(record store.DatabaseRecord, status MountStatus) metadata.DatabaseSummary {
	return metadata.DatabaseSummary{
		DBID:           record.ID,
		Name:           record.Name,
		Aliases:        record.Aliases,
		Description:    record.Description,
		Driver:         string(record.Driver),
		Enabled:        record.Enabled,
		Hidden:         record.Hidden,
		MountOnStartup: record.MountOnStartup,
		Mounted:        status.Mounted,
		LastError:      status.LastError,
	}
}

func closeMountedRepository(mounted MountedRepository) {
	if mounted.Close != nil {
		mounted.Close()
	}
}
