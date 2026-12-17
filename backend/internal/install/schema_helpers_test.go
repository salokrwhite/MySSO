package install

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"

	gomysql "github.com/go-sql-driver/mysql"
)

type stubSchemaState struct {
	mu       sync.Mutex
	tables   map[string]bool
	columns  map[string]map[string]bool
	indexes  map[string]map[string]bool
	execLog  []string
	queryLog []string
	failDup  map[string]uint16
}

func newStubSchemaState() *stubSchemaState {
	return &stubSchemaState{
		tables:  map[string]bool{},
		columns: map[string]map[string]bool{},
		indexes: map[string]map[string]bool{},
		failDup: map[string]uint16{},
	}
}

func (s *stubSchemaState) registerTable(table string, cols, idxs []string) {
	t := strings.ToLower(table)
	s.tables[t] = true
	if s.columns[t] == nil {
		s.columns[t] = map[string]bool{}
	}
	for _, c := range cols {
		s.columns[t][strings.ToLower(c)] = true
	}
	if s.indexes[t] == nil {
		s.indexes[t] = map[string]bool{}
	}
	for _, idx := range idxs {
		s.indexes[t][strings.ToLower(idx)] = true
	}
}

type stubSchemaDriver struct {
	state *stubSchemaState
}

func (d *stubSchemaDriver) Open(string) (driver.Conn, error) {
	return &stubSchemaConn{state: d.state}, nil
}

type stubSchemaConn struct {
	state *stubSchemaState
}

func (c *stubSchemaConn) Prepare(query string) (driver.Stmt, error) {
	return nil, fmt.Errorf("prepare not implemented")
}
func (c *stubSchemaConn) Close() error              { return nil }
func (c *stubSchemaConn) Begin() (driver.Tx, error) { return nil, fmt.Errorf("tx not implemented") }

func (c *stubSchemaConn) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	q := strings.TrimSpace(query)
	c.state.mu.Lock()
	defer c.state.mu.Unlock()
	c.state.execLog = append(c.state.execLog, q)

	for substr, code := range c.state.failDup {
		if strings.Contains(q, substr) {
			return nil, &gomysql.MySQLError{Number: code, Message: "simulated duplicate"}
		}
	}

	lower := strings.ToLower(q)
	if strings.Contains(lower, "create table") && strings.Contains(lower, "user_risk_summaries") {
		c.state.registerTable(
			"user_risk_summaries",
			[]string{"user_id", "login_success_count", "step_up_count", "captcha_count", "comprehensive_score", "last_event_type", "last_ip_region", "last_client_type"},
			[]string{"PRIMARY", "idx_user_risk_summaries_score", "idx_user_risk_summaries_event_score", "idx_user_risk_summaries_level_score"},
		)
	}
	if strings.Contains(lower, "alter table") && strings.Contains(lower, "add index") {
		for tbl, idxs := range c.state.indexes {
			if strings.Contains(lower, "alter table "+tbl) {
				for idx := range idxs {
					if strings.Contains(lower, " "+idx+" ") {
						return nil, &gomysql.MySQLError{Number: 1061, Message: "Duplicate key name: " + idx}
					}
				}
			}
		}
	}
	if strings.Contains(lower, "alter table") && strings.Contains(lower, "drop index") {
		fields := strings.Fields(lower)
		// Expected form: alter table <tbl> drop index <idx>
		if len(fields) >= 6 && fields[0] == "alter" && fields[1] == "table" && fields[3] == "drop" && fields[4] == "index" {
			tbl := fields[2]
			idx := fields[5]
			if c.state.indexes[tbl] == nil || !c.state.indexes[tbl][idx] {
				return nil, &gomysql.MySQLError{Number: mysqlErrCantDropKey, Message: "Can't DROP '" + idx + "'; check that column/key exists"}
			}
			delete(c.state.indexes[tbl], idx)
		}
	}
	return driver.RowsAffected(1), nil
}

func (c *stubSchemaConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	trimmed := strings.TrimSpace(query)
	q := strings.ToLower(trimmed)
	c.state.mu.Lock()
	defer c.state.mu.Unlock()
	c.state.queryLog = append(c.state.queryLog, trimmed)

	if strings.Contains(q, "select column_name from information_schema.columns") && len(args) == 1 {
		tbl := strings.ToLower(fmt.Sprint(args[0].Value))
		var rows [][]driver.Value
		for col := range c.state.columns[tbl] {
			rows = append(rows, []driver.Value{col})
		}
		return &stubRows{cols: []string{"column_name"}, data: rows}, nil
	}
	if strings.Contains(q, "select distinct index_name from information_schema.statistics") && len(args) == 1 {
		tbl := strings.ToLower(fmt.Sprint(args[0].Value))
		var rows [][]driver.Value
		for idx := range c.state.indexes[tbl] {
			rows = append(rows, []driver.Value{idx})
		}
		return &stubRows{cols: []string{"index_name"}, data: rows}, nil
	}
	if strings.Contains(q, "count(*)") && strings.Contains(q, "information_schema.columns") && len(args) == 2 {
		tbl := strings.ToLower(fmt.Sprint(args[0].Value))
		col := strings.ToLower(fmt.Sprint(args[1].Value))
		cnt := int64(0)
		if c.state.columns[tbl][col] {
			cnt = 1
		}
		return &stubRows{cols: []string{"cnt"}, data: [][]driver.Value{{cnt}}}, nil
	}
	if strings.Contains(q, "count(*)") && strings.Contains(q, "information_schema.statistics") && len(args) == 2 {
		tbl := strings.ToLower(fmt.Sprint(args[0].Value))
		idx := strings.ToLower(fmt.Sprint(args[1].Value))
		cnt := int64(0)
		if c.state.indexes[tbl][idx] {
			cnt = 1
		}
		return &stubRows{cols: []string{"cnt"}, data: [][]driver.Value{{cnt}}}, nil
	}
	return &stubRows{cols: []string{"val"}}, nil
}

type stubRows struct {
	cols []string
	data [][]driver.Value
	pos  int
}

func (r *stubRows) Columns() []string { return r.cols }
func (r *stubRows) Close() error      { return nil }
func (r *stubRows) Next(dest []driver.Value) error {
	if r.pos >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.pos])
	r.pos++
	return nil
}

func openStubSchemaDB(t *testing.T, state *stubSchemaState) *sql.DB {
	t.Helper()
	drvName := fmt.Sprintf("stub_schema_%s_%d", t.Name(), len(sql.Drivers()))
	sql.Register(drvName, &stubSchemaDriver{state: state})
	db, err := sql.Open(drvName, "")
	if err != nil {
		t.Fatalf("open stub db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestEnsureTableUpdatesSnapshotAndPreventsDuplicateAlter(t *testing.T) {
	state := newStubSchemaState()
	db := openStubSchemaDB(t, state)

	activeSchemaMetaMu.Lock()
	activeSchemaMeta = &schemaMetadataSnapshot{
		tables:  map[string]bool{},
		columns: map[string]bool{},
		indexes: map[string]bool{},
	}
	activeSchemaMetaMu.Unlock()
	t.Cleanup(func() {
		activeSchemaMetaMu.Lock()
		activeSchemaMeta = nil
		activeSchemaMetaMu.Unlock()
	})

	created, err := ensureTable(db, "user_risk_summaries", `CREATE TABLE IF NOT EXISTS user_risk_summaries (id INT)`)
	if err != nil {
		t.Fatalf("ensureTable failed: %v", err)
	}
	if !created {
		t.Fatalf("expected created=true for missing table")
	}

	// Subsequent ensureColumn and ensureIndex must see refreshed snapshot metadata and issue zero ALTER statements.
	beforeExecCount := len(state.execLog)
	if err := ensureColumn(db, "user_risk_summaries", "comprehensive_score", `ALTER TABLE user_risk_summaries ADD COLUMN comprehensive_score INT`); err != nil {
		t.Fatalf("ensureColumn failed: %v", err)
	}
	if err := ensureIndex(db, "user_risk_summaries", "idx_user_risk_summaries_event_score", `ALTER TABLE user_risk_summaries ADD INDEX idx_user_risk_summaries_event_score (comprehensive_score)`); err != nil {
		t.Fatalf("ensureIndex failed: %v", err)
	}
	if len(state.execLog) != beforeExecCount {
		t.Fatalf("expected 0 ALTER statements after ensureTable snapshot refresh, got: %v", state.execLog[beforeExecCount:])
	}
}

func TestEnsureColumnAndIndexTolerateConcurrentMySQLDuplicateErrors(t *testing.T) {
	state := newStubSchemaState()
	state.registerTable("users", []string{"id"}, nil)
	state.failDup["ADD COLUMN race_col"] = mysqlErrDuplicateColumn
	state.failDup["ADD INDEX idx_race"] = mysqlErrDuplicateKey
	db := openStubSchemaDB(t, state)

	activeSchemaMetaMu.Lock()
	activeSchemaMeta = &schemaMetadataSnapshot{
		tables:  map[string]bool{"users": true},
		columns: map[string]bool{"users.id": true},
		indexes: map[string]bool{},
	}
	activeSchemaMetaMu.Unlock()
	t.Cleanup(func() {
		activeSchemaMetaMu.Lock()
		activeSchemaMeta = nil
		activeSchemaMetaMu.Unlock()
	})

	if err := ensureColumn(db, "users", "race_col", `ALTER TABLE users ADD COLUMN race_col INT`); err != nil {
		t.Fatalf("expected MySQL 1060 duplicate column to be treated as idempotent, got: %v", err)
	}
	if err := ensureIndex(db, "users", "idx_race", `ALTER TABLE users ADD INDEX idx_race (race_col)`); err != nil {
		t.Fatalf("expected MySQL 1061 duplicate index to be treated as idempotent, got: %v", err)
	}
}

func TestCleanupOrphanOrgResourcesPreservesPlatformAPIResourcesAndSkipsDeleteWhenClean(t *testing.T) {
	state := newStubSchemaState()
	for _, tbl := range []string{"organizations", "api_resources", "org_resource_delegations", "users", "client_apps", "org_groups"} {
		state.registerTable(tbl, []string{"id"}, nil)
	}
	db := openStubSchemaDB(t, state)

	activeSchemaMetaMu.Lock()
	activeSchemaMeta = &schemaMetadataSnapshot{
		tables: map[string]bool{
			"organizations":            true,
			"api_resources":            true,
			"org_resource_delegations": true,
			"users":                    true,
			"client_apps":              true,
			"org_groups":               true,
		},
		columns: map[string]bool{},
		indexes: map[string]bool{
			"org_resource_delegations.idx_org_res_delegation_res_only":  true,
			"org_resource_delegations.idx_org_res_delegation_user_only": true,
		},
	}
	activeSchemaMetaMu.Unlock()
	t.Cleanup(func() {
		activeSchemaMetaMu.Lock()
		activeSchemaMeta = nil
		activeSchemaMetaMu.Unlock()
	})

	if err := cleanupOrphanOrgResourcesAndDelegations(db); err != nil {
		t.Fatalf("cleanupOrphanOrgResourcesAndDelegations failed: %v", err)
	}
	if len(state.execLog) != 0 {
		t.Fatalf("expected 0 DELETE write locks when no orphans exist, got %d: %v", len(state.execLog), state.execLog)
	}
	if len(state.queryLog) != 5 {
		t.Fatalf("expected 5 lock-free orphan SELECT queries, got %d: %v", len(state.queryLog), state.queryLog)
	}
	if !strings.Contains(state.queryLog[0], "ar.org_id <> ''") {
		t.Fatalf("platform api_resources guard (ar.org_id <> '') missing in query: %s", state.queryLog[0])
	}
}

func TestColumnExistsDoesNotPoisonPartialTableSnapshot(t *testing.T) {
	state := newStubSchemaState()
	state.registerTable("legacy_tbl", []string{"col_a", "col_b"}, nil)
	db := openStubSchemaDB(t, state)

	// Snapshot was created when legacy_tbl was NOT in snap.tables.
	activeSchemaMetaMu.Lock()
	activeSchemaMeta = &schemaMetadataSnapshot{
		tables:  map[string]bool{},
		columns: map[string]bool{},
		indexes: map[string]bool{},
	}
	activeSchemaMetaMu.Unlock()
	t.Cleanup(func() {
		activeSchemaMetaMu.Lock()
		activeSchemaMeta = nil
		activeSchemaMetaMu.Unlock()
	})

	hasA, err := columnExists(db, "legacy_tbl", "col_a")
	if err != nil || !hasA {
		t.Fatalf("expected col_a to exist, got hasA=%v err=%v", hasA, err)
	}
	// Checking col_b next must NOT falsely return false due to partial table caching.
	hasB, err := columnExists(db, "legacy_tbl", "col_b")
	if err != nil || !hasB {
		t.Fatalf("expected col_b to exist without snapshot poisoning, got hasB=%v err=%v", hasB, err)
	}
}

func TestDropIndexIfExistsUpdatesSnapshotAndToleratesMissingKey(t *testing.T) {
	state := newStubSchemaState()
	state.registerTable(
		"consents",
		[]string{"id", "client_id", "created_at"},
		[]string{"PRIMARY", "idx_consents_client_id", "idx_consents_client_created_at"},
	)
	state.registerTable(
		"roles",
		[]string{"id", "scope", "org_id", "code"},
		[]string{"PRIMARY", "uniq_roles_scope_org_code"},
	)
	db := openStubSchemaDB(t, state)

	activeSchemaMetaMu.Lock()
	activeSchemaMeta = &schemaMetadataSnapshot{
		tables: map[string]bool{
			"consents": true,
			"roles":    true,
		},
		columns: map[string]bool{},
		indexes: map[string]bool{
			"consents.idx_consents_client_id":         true,
			"consents.idx_consents_client_created_at": true,
			"roles.uniq_roles_scope_org_code":         true,
			// Simulate stale snapshot entry where concurrent worker already dropped idx_roles_scope_org (triggers 1091).
			"roles.idx_roles_scope_org": true,
		},
	}
	activeSchemaMetaMu.Unlock()
	t.Cleanup(func() {
		activeSchemaMetaMu.Lock()
		activeSchemaMeta = nil
		activeSchemaMetaMu.Unlock()
	})

	if err := dropIndexIfExists(db, "consents", "idx_consents_client_id"); err != nil {
		t.Fatalf("dropIndexIfExists failed: %v", err)
	}
	if len(state.execLog) != 1 {
		t.Fatalf("expected 1 DROP INDEX statement, got %d: %v", len(state.execLog), state.execLog)
	}

	// Second call must hit O(1) snapshot short-circuit with 0 Exec and 0 Query.
	beforeExec := len(state.execLog)
	beforeQuery := len(state.queryLog)
	if err := dropIndexIfExists(db, "consents", "idx_consents_client_id"); err != nil {
		t.Fatalf("second dropIndexIfExists failed: %v", err)
	}
	if len(state.execLog) != beforeExec || len(state.queryLog) != beforeQuery {
		t.Fatalf("expected 0 SQL on second dropIndexIfExists, got exec=%d query=%d", len(state.execLog)-beforeExec, len(state.queryLog)-beforeQuery)
	}

	// Concurrent race where DB returns MySQL 1091 must be tolerated idempotently and clear snapshot.
	if err := dropIndexIfExists(db, "roles", "idx_roles_scope_org"); err != nil {
		t.Fatalf("expected MySQL 1091 to be tolerated idempotently, got: %v", err)
	}
	beforeExec = len(state.execLog)
	beforeQuery = len(state.queryLog)
	if err := dropRedundantLegacyIndexes(db); err != nil {
		t.Fatalf("dropRedundantLegacyIndexes failed: %v", err)
	}
	if len(state.execLog) != beforeExec || len(state.queryLog) != beforeQuery {
		t.Fatalf("expected 0 SQL on subsequent dropRedundantLegacyIndexes, got exec=%d query=%d", len(state.execLog)-beforeExec, len(state.queryLog)-beforeQuery)
	}
}
