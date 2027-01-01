// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0
package testutil

import (
	"context"

	"github.com/contentways/poweradmin-go/v5/poweradmin"
)

// MockRecordClient implements state.RecordClient for testing.
// Each method can be overridden by setting the corresponding function field.
// Unset fields return zero values and no error by default.
type MockRecordClient struct {
	GetByIDFn           func(ctx context.Context, zoneID int, recordID string) (*poweradmin.Record, *poweradmin.Response, error)
	ListFn              func(ctx context.Context, zoneID int, opts poweradmin.RecordListOpts) ([]*poweradmin.Record, *poweradmin.Response, error)
	AllFn               func(ctx context.Context, zoneID int) ([]*poweradmin.Record, error)
	CreateFn            func(ctx context.Context, zoneID int, opts poweradmin.RecordCreateOpts) (string, *poweradmin.Response, error)
	UpdateFn            func(ctx context.Context, zoneID int, recordID string, opts poweradmin.RecordUpdateOpts) (*poweradmin.Record, *poweradmin.Response, error)
	DeleteFn            func(ctx context.Context, zoneID int, recordID string) (*poweradmin.Response, error)
	BulkFn              func(ctx context.Context, zoneID int, ops []poweradmin.BulkRecordOperation) (*poweradmin.BulkRecordsResult, *poweradmin.Response, error)
	AllWithCommentsFn   func(ctx context.Context, zoneID int, opts poweradmin.RecordListOptions) ([]*poweradmin.RecordWithComment, error)
	ListWithCommentsFn  func(ctx context.Context, zoneID int, opts poweradmin.RecordListOptions) ([]*poweradmin.RecordWithComment, *poweradmin.Response, error)
	CreateWithCommentFn func(ctx context.Context, zoneID int, opts poweradmin.RecordCreateOpts, comment string) (*poweradmin.RecordWithComment, *poweradmin.Response, error)
	UpdateWithCommentFn func(ctx context.Context, zoneID int, recordID string, opts poweradmin.RecordUpdateOpts, comment *string) (*poweradmin.RecordWithComment, *poweradmin.Response, error)
}

func (m *MockRecordClient) GetByID(ctx context.Context, zoneID int, recordID string) (*poweradmin.Record, *poweradmin.Response, error) {
	if m.GetByIDFn != nil {
		return m.GetByIDFn(ctx, zoneID, recordID)
	}
	return nil, nil, nil
}

func (m *MockRecordClient) List(ctx context.Context, zoneID int, opts poweradmin.RecordListOpts) ([]*poweradmin.Record, *poweradmin.Response, error) {
	if m.ListFn != nil {
		return m.ListFn(ctx, zoneID, opts)
	}
	return nil, nil, nil
}

func (m *MockRecordClient) All(ctx context.Context, zoneID int) ([]*poweradmin.Record, error) {
	if m.AllFn != nil {
		return m.AllFn(ctx, zoneID)
	}
	return nil, nil
}

func (m *MockRecordClient) Create(ctx context.Context, zoneID int, opts poweradmin.RecordCreateOpts) (string, *poweradmin.Response, error) {
	if m.CreateFn != nil {
		return m.CreateFn(ctx, zoneID, opts)
	}
	return "", nil, nil
}

func (m *MockRecordClient) Update(ctx context.Context, zoneID int, recordID string, opts poweradmin.RecordUpdateOpts) (*poweradmin.Record, *poweradmin.Response, error) {
	if m.UpdateFn != nil {
		return m.UpdateFn(ctx, zoneID, recordID, opts)
	}
	return nil, nil, nil
}

func (m *MockRecordClient) Delete(ctx context.Context, zoneID int, recordID string) (*poweradmin.Response, error) {
	if m.DeleteFn != nil {
		return m.DeleteFn(ctx, zoneID, recordID)
	}
	return nil, nil
}

func (m *MockRecordClient) Bulk(ctx context.Context, zoneID int, ops []poweradmin.BulkRecordOperation) (*poweradmin.BulkRecordsResult, *poweradmin.Response, error) {
	if m.BulkFn != nil {
		return m.BulkFn(ctx, zoneID, ops)
	}
	return nil, nil, nil
}

func (m *MockRecordClient) AllWithComments(ctx context.Context, zoneID int, opts poweradmin.RecordListOptions) ([]*poweradmin.RecordWithComment, error) {
	if m.AllWithCommentsFn != nil {
		return m.AllWithCommentsFn(ctx, zoneID, opts)
	}
	records, err := m.All(ctx, zoneID)
	if err != nil {
		return nil, err
	}
	items := make([]*poweradmin.RecordWithComment, len(records))
	for i, r := range records {
		if r != nil {
			items[i] = &poweradmin.RecordWithComment{Record: *r}
		}
	}
	return items, nil
}

func (m *MockRecordClient) ListWithComments(ctx context.Context, zoneID int, opts poweradmin.RecordListOptions) ([]*poweradmin.RecordWithComment, *poweradmin.Response, error) {
	if m.ListWithCommentsFn != nil {
		return m.ListWithCommentsFn(ctx, zoneID, opts)
	}
	return nil, nil, nil
}

func (m *MockRecordClient) CreateWithComment(ctx context.Context, zoneID int, opts poweradmin.RecordCreateOpts, comment string) (*poweradmin.RecordWithComment, *poweradmin.Response, error) {
	if m.CreateWithCommentFn != nil {
		return m.CreateWithCommentFn(ctx, zoneID, opts, comment)
	}
	id, resp, err := m.Create(ctx, zoneID, opts)
	if err != nil {
		return nil, resp, err
	}
	return &poweradmin.RecordWithComment{Record: poweradmin.Record{ID: id}}, resp, nil
}

func (m *MockRecordClient) UpdateWithComment(ctx context.Context, zoneID int, recordID string, opts poweradmin.RecordUpdateOpts, comment *string) (*poweradmin.RecordWithComment, *poweradmin.Response, error) {
	if m.UpdateWithCommentFn != nil {
		return m.UpdateWithCommentFn(ctx, zoneID, recordID, opts, comment)
	}
	record, resp, err := m.Update(ctx, zoneID, recordID, opts)
	if record == nil {
		return nil, resp, err
	}
	return &poweradmin.RecordWithComment{Record: *record}, resp, err
}
