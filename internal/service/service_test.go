package service

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/example/hydrological-sampling-bottle/internal/clock"
	"github.com/example/hydrological-sampling-bottle/internal/model"
	"github.com/example/hydrological-sampling-bottle/internal/store"
)

func setupTestService(now time.Time) (*Service, *store.MemoryStore) {
	memStore := store.NewMemoryStore()
	fixedClock := clock.NewFixedClock(now)
	svc := NewService(memStore, fixedClock)
	return svc, memStore
}

func createTestBatch(t *testing.T, svc *Service, batchID string, bottleIDs ...string) {
	t.Helper()
	batch := model.Batch{
		ID:        batchID,
		BottleIDs: bottleIDs,
	}
	if _, err := svc.CreateBatch(batch); err != nil {
		t.Fatalf("CreateBatch failed: %v", err)
	}
}

func TestAssignBottle_Success(t *testing.T) {
	now := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)
	svc, _ := setupTestService(now)
	createTestBatch(t, svc, "B001", "BTL001")

	bottle, err := svc.AssignBottle("BTL001", "张三")
	if err != nil {
		t.Fatalf("AssignBottle failed: %v", err)
	}
	if bottle.Status != model.StatusAssigned {
		t.Errorf("status = %v, want %v", bottle.Status, model.StatusAssigned)
	}
	if bottle.AssignedTo != "张三" {
		t.Errorf("assigned_to = %v, want 张三", bottle.AssignedTo)
	}
	if !bottle.AssignedAt.Equal(now) {
		t.Errorf("assigned_at = %v, want %v", bottle.AssignedAt, now)
	}
}

func TestAssignBottle_InvalidTransition(t *testing.T) {
	now := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)
	svc, _ := setupTestService(now)
	createTestBatch(t, svc, "B001", "BTL001")

	// 第一次领用成功
	if _, err := svc.AssignBottle("BTL001", "张三"); err != nil {
		t.Fatalf("first assign failed: %v", err)
	}
	// 第二次领用应该失败
	_, err := svc.AssignBottle("BTL001", "李四")
	if err != ErrInvalidTransition {
		t.Errorf("expected ErrInvalidTransition, got %v", err)
	}
}

func TestRegisterSample_Success(t *testing.T) {
	now := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)
	svc, _ := setupTestService(now)
	createTestBatch(t, svc, "B001", "BTL001")

	// 领用
	if _, err := svc.AssignBottle("BTL001", "张三"); err != nil {
		t.Fatalf("assign failed: %v", err)
	}

	sampleTime := now.Add(2 * time.Hour)
	bottle, err := svc.RegisterSample("BTL001", "长江", "李四", sampleTime)
	if err != nil {
		t.Fatalf("RegisterSample failed: %v", err)
	}
	if bottle.Status != model.StatusSampled {
		t.Errorf("status = %v, want %v", bottle.Status, model.StatusSampled)
	}
	if bottle.SampleInfo == nil || bottle.SampleInfo.River != "长江" || bottle.SampleInfo.Sampler != "李四" || !bottle.SampleInfo.SampledAt.Equal(sampleTime) {
		t.Errorf("sample info incorrect: %+v", bottle.SampleInfo)
	}
}

func TestRegisterSample_TimeTooEarly(t *testing.T) {
	now := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)
	svc, _ := setupTestService(now)
	createTestBatch(t, svc, "B001", "BTL001")

	if _, err := svc.AssignBottle("BTL001", "张三"); err != nil {
		t.Fatalf("assign failed: %v", err)
	}

	earlyTime := now.Add(-1 * time.Hour)
	_, err := svc.RegisterSample("BTL001", "长江", "李四", earlyTime)
	if err != ErrSampleTimeTooEarly {
		t.Errorf("expected ErrSampleTimeTooEarly, got %v", err)
	}
}

func TestHandoverBottle_Success(t *testing.T) {
	now := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)
	svc, _ := setupTestService(now)
	createTestBatch(t, svc, "B001", "BTL001")

	if _, err := svc.AssignBottle("BTL001", "张三"); err != nil {
		t.Fatalf("assign failed: %v", err)
	}
	sampleTime := now.Add(1 * time.Hour)
	if _, err := svc.RegisterSample("BTL001", "长江", "李四", sampleTime); err != nil {
		t.Fatalf("sample failed: %v", err)
	}

	handoverTime := sampleTime.Add(1 * time.Hour)
	bottle, err := svc.HandoverBottle("BTL001", "李四", "王五", handoverTime)
	if err != nil {
		t.Fatalf("HandoverBottle failed: %v", err)
	}
	if bottle.Status != model.StatusHandedOver {
		t.Errorf("status = %v, want %v", bottle.Status, model.StatusHandedOver)
	}
	if bottle.HandoverInfo == nil || bottle.HandoverInfo.HandedOverBy != "李四" || bottle.HandoverInfo.ReceivedBy != "王五" || !bottle.HandoverInfo.HandedOverAt.Equal(handoverTime) {
		t.Errorf("handover info incorrect: %+v", bottle.HandoverInfo)
	}
}

func TestHandoverBottle_DuplicateHandover(t *testing.T) {
	now := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)
	svc, _ := setupTestService(now)
	createTestBatch(t, svc, "B001", "BTL001")

	if _, err := svc.AssignBottle("BTL001", "张三"); err != nil {
		t.Fatalf("assign failed: %v", err)
	}
	sampleTime := now.Add(1 * time.Hour)
	if _, err := svc.RegisterSample("BTL001", "长江", "李四", sampleTime); err != nil {
		t.Fatalf("sample failed: %v", err)
	}
	handoverTime := sampleTime.Add(1 * time.Hour)
	if _, err := svc.HandoverBottle("BTL001", "李四", "王五", handoverTime); err != nil {
		t.Fatalf("first handover failed: %v", err)
	}

	// 第二次交接应失败
	_, err := svc.HandoverBottle("BTL001", "李四", "赵六", handoverTime.Add(1*time.Hour))
	if err != ErrInvalidTransition {
		t.Errorf("expected ErrInvalidTransition, got %v", err)
	}
}

func TestGetPendingSamples_RiverFilter(t *testing.T) {
	now := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)
	svc, _ := setupTestService(now)
	createTestBatch(t, svc, "B001", "BTL001", "BTL002", "BTL003")

	// 领用三个瓶子
	for _, id := range []string{"BTL001", "BTL002", "BTL003"} {
		if _, err := svc.AssignBottle(id, "张三"); err != nil {
			t.Fatalf("assign %s failed: %v", id, err)
		}
	}

	// 采样：河段分别为长江、黄河、长江
	sampleTime := now.Add(1 * time.Hour)
	if _, err := svc.RegisterSample("BTL001", "长江", "李四", sampleTime); err != nil {
		t.Fatalf("sample BTL001 failed: %v", err)
	}
	if _, err := svc.RegisterSample("BTL002", "黄河", "李四", sampleTime); err != nil {
		t.Fatalf("sample BTL002 failed: %v", err)
	}
	if _, err := svc.RegisterSample("BTL003", "长江", "李四", sampleTime); err != nil {
		t.Fatalf("sample BTL003 failed: %v", err)
	}

	// 查询长江待检测样品，应返回两个
	pending := svc.GetPendingSamples("长江")
	if len(pending) != 2 {
		t.Fatalf("expected 2 pending samples, got %d", len(pending))
	}
	for _, b := range pending {
		if b.SampleInfo == nil || b.SampleInfo.River != "长江" {
			t.Errorf("unexpected bottle in pending list: %+v", b)
		}
	}

	// 查询黄河，应返回一个
	pending = svc.GetPendingSamples("黄河")
	if len(pending) != 1 {
		t.Fatalf("expected 1 pending sample, got %d", len(pending))
	}
	if pending[0].ID != "BTL002" {
		t.Errorf("expected BTL002, got %s", pending[0].ID)
	}
}

func TestCreateBatch_UsesClockAndCopiesBottleIDs(t *testing.T) {
	now := time.Date(2024, 2, 1, 9, 30, 0, 0, time.UTC)
	svc, memStore := setupTestService(now)
	bottleIDs := []string{"BTL002", "BTL001"}

	batch, err := svc.CreateBatch(model.Batch{ID: "B001", BottleIDs: bottleIDs})
	if err != nil {
		t.Fatalf("CreateBatch failed: %v", err)
	}
	if !batch.CreatedAt.Equal(now) {
		t.Fatalf("created_at = %v, want %v", batch.CreatedAt, now)
	}

	bottleIDs[0] = "CHANGED"
	stored, ok := memStore.GetBatch("B001")
	if !ok {
		t.Fatal("created batch not found")
	}
	if stored.BottleIDs[0] != "BTL002" {
		t.Fatalf("stored bottle ids changed through caller slice: %v", stored.BottleIDs)
	}
	stored.BottleIDs[0] = "CHANGED_AGAIN"
	storedAgain, _ := memStore.GetBatch("B001")
	if storedAgain.BottleIDs[0] != "BTL002" {
		t.Fatalf("stored bottle ids changed through returned slice: %v", storedAgain.BottleIDs)
	}
}

func TestCreateBatch_RejectsDuplicateBottleID(t *testing.T) {
	now := time.Date(2024, 2, 1, 9, 30, 0, 0, time.UTC)
	svc, _ := setupTestService(now)

	_, err := svc.CreateBatch(model.Batch{ID: "B001", BottleIDs: []string{"BTL001", "BTL001"}})
	if !errors.Is(err, store.ErrBottleExists) {
		t.Fatalf("CreateBatch error = %v, want %v", err, store.ErrBottleExists)
	}
}

func TestCreateBatch_AllowsBottleReuseAfterHandover(t *testing.T) {
	now := time.Date(2024, 2, 1, 9, 30, 0, 0, time.UTC)
	svc, _ := setupTestService(now)
	createTestBatch(t, svc, "B001", "BTL001")
	if _, err := svc.AssignBottle("BTL001", "张三"); err != nil {
		t.Fatalf("AssignBottle failed: %v", err)
	}
	if _, err := svc.RegisterSample("BTL001", "长江", "李四", now); err != nil {
		t.Fatalf("RegisterSample failed: %v", err)
	}
	if _, err := svc.HandoverBottle("BTL001", "李四", "王五", now); err != nil {
		t.Fatalf("HandoverBottle failed: %v", err)
	}

	if _, err := svc.CreateBatch(model.Batch{ID: "B002", BottleIDs: []string{"BTL001"}}); err != nil {
		t.Fatalf("reuse completed bottle failed: %v", err)
	}
	bottle, err := svc.AssignBottle("BTL001", "赵六")
	if err != nil {
		t.Fatalf("assign reused bottle failed: %v", err)
	}
	if bottle.BatchID != "B002" {
		t.Fatalf("batch_id = %q, want B002", bottle.BatchID)
	}
}

func TestAssignBottle_ConcurrentOnlyOneSucceeds(t *testing.T) {
	now := time.Date(2024, 2, 1, 9, 30, 0, 0, time.UTC)
	svc, _ := setupTestService(now)
	createTestBatch(t, svc, "B001", "BTL001")

	var successes atomic.Int32
	var invalidTransitions atomic.Int32
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := svc.AssignBottle("BTL001", "张三")
			switch {
			case err == nil:
				successes.Add(1)
			case errors.Is(err, ErrInvalidTransition):
				invalidTransitions.Add(1)
			default:
				t.Errorf("unexpected error: %v", err)
			}
		}()
	}
	close(start)
	wg.Wait()

	if successes.Load() != 1 || invalidTransitions.Load() != 19 {
		t.Fatalf("successes = %d, invalid transitions = %d", successes.Load(), invalidTransitions.Load())
	}
}

func TestDefaultTimesUseInjectedClock(t *testing.T) {
	now := time.Date(2024, 2, 1, 9, 30, 0, 0, time.UTC)
	svc, _ := setupTestService(now)
	createTestBatch(t, svc, "B001", "BTL001")
	if _, err := svc.AssignBottle("BTL001", "张三"); err != nil {
		t.Fatalf("AssignBottle failed: %v", err)
	}

	bottle, err := svc.RegisterSample("BTL001", "长江", "李四", time.Time{})
	if err != nil {
		t.Fatalf("RegisterSample failed: %v", err)
	}
	if bottle.SampleInfo == nil || !bottle.SampleInfo.SampledAt.Equal(now) {
		t.Fatalf("sampled_at = %v, want %v", bottle.SampleInfo, now)
	}

	bottle, err = svc.HandoverBottle("BTL001", "李四", "王五", time.Time{})
	if err != nil {
		t.Fatalf("HandoverBottle failed: %v", err)
	}
	if bottle.HandoverInfo == nil || !bottle.HandoverInfo.HandedOverAt.Equal(now) {
		t.Fatalf("handed_over_at = %v, want %v", bottle.HandoverInfo, now)
	}
}

func TestHandoverBottle_TimeBeforeSampleRejected(t *testing.T) {
	now := time.Date(2024, 2, 1, 9, 30, 0, 0, time.UTC)
	svc, _ := setupTestService(now)
	createTestBatch(t, svc, "B001", "BTL001")
	if _, err := svc.AssignBottle("BTL001", "张三"); err != nil {
		t.Fatalf("AssignBottle failed: %v", err)
	}
	if _, err := svc.RegisterSample("BTL001", "长江", "李四", now.Add(2*time.Hour)); err != nil {
		t.Fatalf("RegisterSample failed: %v", err)
	}

	_, err := svc.HandoverBottle("BTL001", "李四", "王五", now.Add(time.Hour))
	if !errors.Is(err, ErrHandoverTimeTooEarly) {
		t.Fatalf("HandoverBottle error = %v, want %v", err, ErrHandoverTimeTooEarly)
	}
}

func TestGetBottleCopiesHandoverInfo(t *testing.T) {
	now := time.Date(2024, 2, 1, 9, 30, 0, 0, time.UTC)
	svc, memStore := setupTestService(now)
	createTestBatch(t, svc, "B001", "BTL001")
	if _, err := svc.AssignBottle("BTL001", "张三"); err != nil {
		t.Fatalf("AssignBottle failed: %v", err)
	}
	if _, err := svc.RegisterSample("BTL001", "长江", "李四", now.Add(time.Hour)); err != nil {
		t.Fatalf("RegisterSample failed: %v", err)
	}
	if _, err := svc.HandoverBottle("BTL001", "李四", "王五", now.Add(2*time.Hour)); err != nil {
		t.Fatalf("HandoverBottle failed: %v", err)
	}

	first, ok := memStore.GetBottle("BTL001")
	if !ok || first.HandoverInfo == nil {
		t.Fatal("handed-over bottle not found")
	}
	first.HandoverInfo.ReceivedBy = "篡改接收人"
	second, _ := memStore.GetBottle("BTL001")
	if second.HandoverInfo.ReceivedBy != "王五" {
		t.Fatalf("stored handover info was changed through query result: %+v", second.HandoverInfo)
	}
}

// TestHandoverBottleReturnValueDoesNotPolluteStorage 复现返回值污染存储的问题：
// 通过交接接口拿到返回对象后，直接修改其接收人，不应连带篡改服务中已保存的交接记录，
// 否则后续查询会看到未经更新接口写入的内容。
func TestHandoverBottleReturnValueDoesNotPolluteStorage(t *testing.T) {
	now := time.Date(2024, 2, 1, 9, 30, 0, 0, time.UTC)
	svc, memStore := setupTestService(now)
	createTestBatch(t, svc, "B001", "BTL001")
	if _, err := svc.AssignBottle("BTL001", "张三"); err != nil {
		t.Fatalf("AssignBottle failed: %v", err)
	}
	if _, err := svc.RegisterSample("BTL001", "长江", "李四", now.Add(time.Hour)); err != nil {
		t.Fatalf("RegisterSample failed: %v", err)
	}

	// 交接入库，返回对象中记录接收人=王五
	handedOver, err := svc.HandoverBottle("BTL001", "李四", "王五", now.Add(2*time.Hour))
	if err != nil {
		t.Fatalf("HandoverBottle failed: %v", err)
	}
	if handedOver.HandoverInfo == nil {
		t.Fatal("handover info missing on returned bottle")
	}

	// 模拟调用方直接修改返回对象里的接收人（未经更新接口写入）
	handedOver.HandoverInfo.ReceivedBy = "篡改接收人"

	// 后续查询：存储中的交接记录必须仍是王五，未被返回值污染
	stored, ok := memStore.GetBottle("BTL001")
	if !ok || stored.HandoverInfo == nil {
		t.Fatal("handed-over bottle not found in store")
	}
	if stored.HandoverInfo.ReceivedBy != "王五" {
		t.Fatalf("stored handover record polluted by return value: %+v", stored.HandoverInfo)
	}
}
