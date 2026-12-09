package dbs

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"im-server/commons/pbdefines/pbobjs"
	"im-server/services/commonservices/msgdefines"
	"im-server/services/historymsg/storages/models"

	mysqldriver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestRecallHistoryStores(t *testing.T) {
	for channel, table := range map[pbobjs.ChannelType]string{
		pbobjs.ChannelType_Private: "p_hismsgs",
		pbobjs.ChannelType_Group:   "g_hismsgs",
	} {
		stores := RecallHistoryStores(channel)
		if len(stores) != 1 || stores[0].(recallHistoryStore).table != table {
			t.Fatalf("channel %v: expected one store for %s, got %v", channel, table, stores)
		}
	}
	if stores := RecallHistoryStores(pbobjs.ChannelType(0)); len(stores) != 0 {
		t.Fatalf("unsupported channel has stores: %v", stores)
	}
}

// Run with IM_BATCH_RECALL_MYSQL=1 and mysqld (MySQL 8) on PATH. The test
// starts its own datadir and Unix socket, with no TCP or application config.
func TestRecallMySQL(t *testing.T) {
	db := startRecallTestMySQL(t)
	ddl, err := os.ReadFile("../../../../sql/imserver.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"p_hismsgs", "g_hismsgs"} {
		_, definition, ok := strings.Cut(string(ddl), "CREATE TABLE IF NOT EXISTS `"+table+"` (")
		definition, _, ended := strings.Cut(definition, ";")
		if !ok || !ended {
			t.Fatalf("history table %s not found in sql/imserver.sql", table)
		}
		recallTestExec(t, db, "CREATE TABLE `"+table+"` ("+definition)
		if !db.Migrator().HasColumn(table, "original_msg_body") {
			t.Fatalf("fresh schema is missing %s.original_msg_body", table)
		}
	}
	for _, table := range []string{"p_hismsgs", "g_hismsgs"} {
		t.Run(table, func(t *testing.T) {
			recallTestExec(t, db, "ALTER TABLE `"+table+"` DROP COLUMN original_msg_body")
			store := recallHistoryStore{db: db, table: table}
			testRecallMySQLScope(t, store)
			testRecallMySQLLimitAndPlan(t, store)
		})
	}
}

func testRecallMySQLScope(t *testing.T, store recallHistoryStore) {
	t.Helper()
	ctx := context.Background()
	db, table := store.db, store.table
	scope := models.RecallScope{AppKey: "app", ConverId: "conver", SubChannel: "sub", SenderId: "author", Begin: 10, End: 11}
	type fixture struct {
		app, conver, sub, sender, msgID string
		ts                              int64
		deleted                         int
	}
	for i, row := range []fixture{
		{"app", "conver", "sub", "author", "low", 10, 0},
		{"app", "conver", "sub", "author", "Z", 11, 0},
		{"app", "conver", "sub", "author", "a", 11, 0},
		{"app", "conver", "sub", "author", "a", 11, 0}, // same time and msg_id; break tie by PK
		{"app", "conver", "sub", "author", "old", 9, 0},
		{"app", "conver", "sub", "other", "later", 12, 0},
		{"App", "conver", "sub", "author", "outside", 11, 0},
		{"app", "Conver", "sub", "author", "outside", 11, 0},
		{"app", "conver", "sub ", "author", "outside", 11, 0},
		{"app", "conver", "sUb", "author", "outside", 11, 0},
		{"app", "conver", "sub", "Author", "sendercase", 11, 0},
		{"app", "conver", "sub", "author", "deleted", 11, 1},
	} {
		recallTestExec(t, db, "INSERT INTO `"+table+"` (id,app_key,conver_id,sub_channel,sender_id,msg_id,send_time,is_delete,msg_type,msg_seq_no,msg_body) VALUES (?,?,?,?,?,?,?,?,?,?,?)",
			i+1, row.app, row.conver, row.sub, row.sender, row.msgID, row.ts, row.deleted, "text", 100+i, []byte{byte(i + 1), 0, 0xff})
	}
	pageIDs := func(s models.RecallScope, cursor *models.RecallRow, limit int, want ...int64) []models.RecallRow {
		t.Helper()
		rows, err := store.Page(ctx, s, cursor, limit)
		ids := make([]int64, 0, len(rows))
		for _, row := range rows {
			ids = append(ids, row.ID)
		}
		if err != nil || !slices.Equal(ids, want) {
			t.Fatalf("Page: got IDs %v, %v; want %v", ids, err, want)
		}
		return rows
	}
	pageIDs(scope, nil, 0)
	pageIDs(scope, nil, -1)
	first := pageIDs(scope, nil, 1, 4)
	second := pageIDs(scope, &first[0], 2, 3, 2)
	third := pageIDs(scope, &second[1], 2, 1)
	pageIDs(scope, &third[0], 2)
	if first[0].MsgSeqNo != 103 || first[0].SenderId != "author" || !bytes.Equal(first[0].MsgBody, []byte{4, 0, 0xff}) {
		t.Fatalf("unexpected row payload: %+v", first[0])
	}
	first[0].Replacement = []byte{0xff, 0, 0x80}
	confirmed, err := store.Replace(ctx, scope, first)
	var mysqlErr *mysqldriver.MySQLError
	if len(confirmed) != 0 || !errors.As(err, &mysqlErr) || mysqlErr.Number != 1054 {
		t.Fatalf("missing backup column: %v, %v", confirmed, err)
	}
	if row := pageIDs(scope, nil, 1, 4)[0]; !bytes.Equal(row.MsgBody, first[0].MsgBody) {
		t.Fatalf("original body changed without backup column: %x", row.MsgBody)
	}
	applyRecallTestMigration(t, db)
	recallTestExec(t, db, "UPDATE `"+table+"` SET original_msg_body=? WHERE id=4", []byte("first version"))
	recallTestExec(t, db, "UPDATE `"+table+"` SET is_delete=1 WHERE id=3")
	checkStored := func(id int64, wantType string, body, original []byte) {
		t.Helper()
		var gotType string
		var gotBody, gotOriginal []byte
		err := db.Raw("SELECT msg_type,msg_body,original_msg_body FROM `"+table+"` WHERE id=?", id).Row().Scan(&gotType, &gotBody, &gotOriginal)
		if err != nil || gotType != wantType || !bytes.Equal(gotBody, body) || !bytes.Equal(gotOriginal, original) {
			t.Fatalf("row %d: msg_type=%q body=%x original=%x err=%v", id, gotType, gotBody, gotOriginal, err)
		}
	}
	// Pass rows out of order, including a deleted row and rows outside the
	// sender/range and binary tenant/conversation/subchannel scope.
	rows := append(append(append([]models.RecallRow{}, third...), second...), first...)
	for id := int64(5); id <= 12; id++ {
		ts := int64(11)
		if id == 5 {
			ts = 9
		} else if id == 6 {
			ts = 12
		}
		rows = append(rows, models.RecallRow{ID: id, SendTime: ts})
	}
	for i := range rows {
		rows[i].Replacement = first[0].Replacement
	}
	for i := 0; i < 2; i++ { // includes already-recalled confirmations on retry
		ids, err := store.Replace(ctx, scope, rows)
		slices.Sort(ids)
		if err != nil || !slices.Equal(ids, []string{"Z", "a", "low"}) {
			t.Fatalf("Replace attempt %d: %v, %v", i, ids, err)
		}
	}
	pageIDs(scope, nil, 10)
	recallType := msgdefines.CmdMsgType_RecallInfo
	checkStored(4, recallType, first[0].Replacement, []byte("first version"))
	checkStored(1, recallType, first[0].Replacement, []byte{1, 0, 0xff})
	checkStored(2, recallType, first[0].Replacement, []byte{2, 0, 0xff})
	for _, id := range []int64{3, 5, 6, 7, 8, 9, 10, 11, 12} {
		checkStored(id, "text", []byte{byte(id), 0, 0xff}, nil)
	}
	byID := scope
	byID.MsgIds = []string{"later", "old", "outside", "SENDERCASE", "deleted", "a", "missing"}
	byID.SenderId, byID.Begin, byID.End = "ignored", 20, 19
	later := pageIDs(byID, nil, 1, 6)
	if later[0].SenderId != "other" {
		t.Fatalf("explicit ID selection lost the stored sender: %+v", later[0])
	}
	old := pageIDs(byID, &later[0], 2, 5)
	later[0].Replacement, old[0].Replacement = first[0].Replacement, first[0].Replacement
	ids, err := store.Replace(ctx, byID, append(later, old...))
	if err != nil || !slices.Equal(ids, []string{"later", "old"}) {
		t.Fatalf("Replace by explicit IDs: %v, %v", ids, err)
	}
	// The write must also reject collated-only IDs and exact IDs outside
	// the authorized app/conversation/subchannel, even when given their PKs.
	ids, err = store.Replace(ctx, byID, []models.RecallRow{
		{ID: 7, SendTime: 11, MsgId: "outside", Replacement: first[0].Replacement},
		{ID: 8, SendTime: 11, MsgId: "outside", Replacement: first[0].Replacement},
		{ID: 10, SendTime: 11, MsgId: "outside", Replacement: first[0].Replacement},
		{ID: 11, SendTime: 11, MsgId: "sendercase", Replacement: first[0].Replacement},
		{ID: 12, SendTime: 11, MsgId: "deleted", Replacement: first[0].Replacement},
	})
	if err != nil || len(ids) != 0 {
		t.Fatalf("out-of-scope explicit IDs: %v, %v", ids, err)
	}
	pageIDs(byID, nil, 10)
	checkStored(6, recallType, first[0].Replacement, []byte{6, 0, 0xff})
	checkStored(5, recallType, first[0].Replacement, []byte{5, 0, 0xff})
	checkStored(11, "text", []byte{11, 0, 0xff}, nil)
}

type recallTestQueryLog struct {
	logger.Interface
	sql string
}

func (l *recallTestQueryLog) Trace(_ context.Context, _ time.Time, query func() (string, int64), _ error) {
	l.sql, _ = query()
}

func testRecallMySQLLimitAndPlan(t *testing.T, store recallHistoryStore) {
	t.Helper()
	db, table := store.db, store.table
	recallTestExec(t, db, "INSERT INTO `"+table+"` (app_key,conver_id,sub_channel,sender_id,send_time,msg_id,msg_type,msg_body)"+`
		WITH RECURSIVE seq(n) AS (SELECT 0 UNION ALL SELECT n+1 FROM seq WHERE n<799)
		SELECT 'plan','c','s','u',10*n+j,CONCAT(n,'-',j),'text','x'
		FROM seq CROSS JOIN JSON_TABLE('[0,1,2,3,4,5,6,7,8,9]', '$[*]' COLUMNS(j INT PATH '$')) digits`)
	recallTestExec(t, db, "ANALYZE TABLE `"+table+"`")
	capture := &recallTestQueryLog{Interface: logger.Default}
	store.db = db.Session(&gorm.Session{Logger: capture})
	scope := models.RecallScope{AppKey: "plan", ConverId: "c", SubChannel: "s", SenderId: "u", Begin: 0, End: 7999}
	ctx := context.Background()
	var cursor *models.RecallRow
	for i := range 2 {
		rows, err := store.Page(ctx, scope, cursor, 100)
		if err != nil || len(rows) != 100 || rows[0].SendTime != scope.End-int64(i*100) {
			t.Fatalf("plan page %d: got %d rows, err=%v", i, len(rows), err)
		}
		var plan string
		if err := db.Raw("EXPLAIN ANALYZE " + capture.sql).Row().Scan(&plan); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(plan, "Sort") || !strings.Contains(plan, "idx_sender_time") {
			t.Fatalf("page %d did not stream the time index: %s", i, plan)
		}
		cursor = &rows[len(rows)-1]
	}
	const maxRows = models.BatchRecallRequestLimit
	rows, err := store.Page(ctx, scope, nil, maxRows+1)
	if err != nil || len(rows) != maxRows || rows[maxRows-1].SendTime != scope.End-maxRows+1 {
		t.Fatalf("bounded Page: got %d rows, err=%v", len(rows), err)
	}
	if ids, err := store.Replace(ctx, scope, append(rows, *cursor)); err == nil || len(ids) != 0 {
		t.Fatalf("oversized Replace: got %d IDs, err=%v", len(ids), err)
	}
	for i := range rows {
		rows[i].Replacement = []byte("bounded")
	}
	if ids, err := store.Replace(ctx, scope, rows); err != nil || len(ids) != maxRows {
		t.Fatalf("bounded Replace: got %d IDs, err=%v", len(ids), err)
	}
	if next, err := store.Page(ctx, scope, nil, 1); err != nil || len(next) != 1 || next[0].SendTime != scope.End-maxRows {
		t.Fatalf("first row after bounded Replace: %v, %v", next, err)
	}
}

func recallTestExec(t *testing.T, db *gorm.DB, query string, args ...interface{}) {
	t.Helper()
	if err := db.Exec(query, args...).Error; err != nil {
		t.Fatal(err)
	}
}

func applyRecallTestMigration(t *testing.T, db *gorm.DB) {
	t.Helper()
	migration, err := os.ReadFile("../../../../commons/dbcommons/sqls/20261209.sql")
	if err != nil {
		t.Fatal(err)
	}
	// PREPARE and EXECUTE must use the same connection, as in dbcommons.Upgrade.
	err = db.Connection(func(conn *gorm.DB) error {
		for range 2 { // Also exercise retry after the column already exists.
			for _, statement := range strings.Split(string(migration), ";") {
				if strings.TrimSpace(statement) != "" {
					if err := conn.Exec(statement).Error; err != nil {
						return err
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func startRecallTestMySQL(t *testing.T) *gorm.DB {
	t.Helper()
	if os.Getenv("IM_BATCH_RECALL_MYSQL") != "1" {
		t.Skip("set IM_BATCH_RECALL_MYSQL=1 to run with a disposable MySQL 8 instance")
	}
	bin, err := exec.LookPath("mysqld")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	socket := filepath.Join(dir, "s")
	if len(socket) >= 104 {
		t.Fatal("temporary socket path too long; use a shorter TMPDIR")
	}
	args := []string{"--no-defaults", "--datadir=" + filepath.Join(dir, "data"), "--socket=" + socket,
		"--pid-file=" + filepath.Join(dir, "pid"), "--skip-networking", "--mysqlx=OFF"}
	initCtx, cancelInit := context.WithTimeout(context.Background(), time.Minute)
	defer cancelInit()
	if output, err := exec.CommandContext(initCtx, bin, append(args, "--initialize-insecure")...).CombinedOutput(); err != nil {
		t.Fatalf("initialize disposable MySQL: %v\n%s", err, output)
	}
	logPath := filepath.Join(dir, "mysqld.log")
	cmd := exec.Command(bin, append(args, "--log-error="+logPath)...)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(done)
	}()
	t.Cleanup(func() {
		_ = cmd.Process.Signal(syscall.SIGTERM)
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			_ = cmd.Process.Kill()
			<-done
		}
	})
	config := mysqldriver.NewConfig()
	config.User, config.Net, config.Addr = "root", "unix", socket
	config.Collation = "utf8mb4_general_ci" // Same connection collation as dbcommons.InitMysql.
	conn, err := sql.Open("mysql", config.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	startup, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	for conn.PingContext(startup) != nil {
		select {
		case <-tick.C:
			continue
		case <-done:
		case <-startup.Done():
		}
		log, _ := os.ReadFile(logPath)
		t.Fatalf("disposable MySQL did not start:\n%s", log)
	}
	if _, err := conn.ExecContext(startup, "CREATE DATABASE recall_test"); err != nil {
		t.Fatal(err)
	}
	config.DBName = "recall_test"
	db, err := gorm.Open(mysql.Open(config.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pool.Close() })
	return db
}
