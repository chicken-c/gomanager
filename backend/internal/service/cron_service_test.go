package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/model"
	"github.com/gomanager/gomanager/internal/scheduler"
	"github.com/gomanager/gomanager/pkg/errcode"
)

type mockCronRepo struct {
	jobs map[uint64]*model.SysCronJob
	logs []model.SysCronJobLog
	seq  uint64
}

func newMockCronRepo() *mockCronRepo {
	return &mockCronRepo{jobs: make(map[uint64]*model.SysCronJob)}
}

func (m *mockCronRepo) List(context.Context, dto.CronJobQuery) ([]model.SysCronJob, int64, error) {
	return nil, 0, nil
}
func (m *mockCronRepo) ListEnabled(context.Context) ([]model.SysCronJob, error) { return nil, nil }
func (m *mockCronRepo) GetByID(_ context.Context, id uint64) (*model.SysCronJob, error) {
	j, ok := m.jobs[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	cp := *j
	return &cp, nil
}
func (m *mockCronRepo) ExistsByName(_ context.Context, name string, excludeID uint64) (bool, error) {
	for _, j := range m.jobs {
		if j.Name == name && j.ID != excludeID {
			return true, nil
		}
	}
	return false, nil
}
func (m *mockCronRepo) Create(_ context.Context, job *model.SysCronJob) error {
	m.seq++
	job.ID = m.seq
	cp := *job
	m.jobs[cp.ID] = &cp
	return nil
}
func (m *mockCronRepo) Update(_ context.Context, job *model.SysCronJob) error {
	cp := *job
	m.jobs[cp.ID] = &cp
	return nil
}
func (m *mockCronRepo) UpdateStatus(_ context.Context, id uint64, status int8) error {
	if j, ok := m.jobs[id]; ok {
		j.Status = status
	}
	return nil
}
func (m *mockCronRepo) UpdateLastRunAt(_ context.Context, id uint64, t time.Time) error {
	if j, ok := m.jobs[id]; ok {
		j.LastRunAt = &t
	}
	return nil
}
func (m *mockCronRepo) Delete(_ context.Context, id uint64) error {
	delete(m.jobs, id)
	return nil
}
func (m *mockCronRepo) CreateLog(_ context.Context, log *model.SysCronJobLog) error {
	m.logs = append(m.logs, *log)
	return nil
}
func (m *mockCronRepo) ListLogs(context.Context, uint64, dto.PageQuery) ([]model.SysCronJobLog, int64, error) {
	return m.logs, int64(len(m.logs)), nil
}

func TestCronService_ValidationAndPanicRecovery(t *testing.T) {
	ctx := context.Background()
	repo := newMockCronRepo()
	sch := scheduler.New(repo, nil, nil, nil, nil)
	svc := NewCronService(repo, sch)

	// 1. 未知 job_key 返回 60002
	_, err := svc.Create(ctx, dto.CreateCronJobReq{
		Name:     "非法处理器任务",
		JobKey:   "unknown_handler",
		CronExpr: "*/5 * * * *",
	})
	assert.True(t, errors.Is(err, errcode.ErrUnknownJobHandler))

	// 2. 非法 Cron 表达式（6 位或语法错误）返回 60001
	_, err = svc.Create(ctx, dto.CreateCronJobReq{
		Name:     "非法 Cron 表达式任务",
		JobKey:   "health_check_ping",
		CronExpr: "bad cron expr",
	})
	assert.True(t, errors.Is(err, errcode.ErrInvalidCronExpr))

	// 3. 合法任务创建成功
	id, err := svc.Create(ctx, dto.CreateCronJobReq{
		Name:     "巡检任务",
		JobKey:   "health_check_ping",
		CronExpr: "*/5 * * * *",
		Payload:  "{}",
	})
	require.NoError(t, err)
	assert.Greater(t, id, uint64(0))

	// 4. 注册一个会 panic 的任务验证调度器安全恢复并落失败日志
	sch.Register("panic_demo", "测试 Panic 恢复", func(context.Context, string) (string, error) {
		panic("boom")
	})
	logEntry := sch.ExecuteSync(ctx, &model.SysCronJob{
		BaseModel: model.BaseModel{ID: 99},
		Name:      "panic测试",
		JobKey:    "panic_demo",
	})
	assert.Equal(t, int8(0), logEntry.Status)
	assert.Contains(t, logEntry.ErrorMsg, "boom")
	assert.Len(t, repo.logs, 1)
}
