// Copyright (c) 2026 Contentways
// SPDX-License-Identifier: Apache-2.0

package state

import (
	"context"

	"github.com/contentways/poweradmin-go/v5/poweradmin"
)

// Client exposes only the operations used by CLI commands. The v5 SDK
// owns concrete resource clients, so inject test doubles at this boundary.
type Client struct {
	APIKey             poweradmin.IAPIKeyClient
	APIKeyTemplate     APIKeyTemplateClient
	Zone               ZoneClient
	Record             RecordClient
	RecordWrites       RecordWrites
	RRSet              RRSetClient
	User               UserClient
	Group              GroupClient
	PermissionTemplate PermissionTemplateClient
	DNSSEC             DNSSECClient
	Server             ServerClient
}

// ZoneClient provides the Zone operations used by commands.
type ZoneClient interface {
	GetByID(ctx context.Context, id int) (*poweradmin.Zone, *poweradmin.Response, error)
	GetByName(ctx context.Context, name string) (*poweradmin.Zone, *poweradmin.Response, error)
	All(ctx context.Context) ([]*poweradmin.Zone, error)
	Create(ctx context.Context, opts poweradmin.ZoneCreateOpts) (int, *poweradmin.Response, error)
	Delete(ctx context.Context, id int) (*poweradmin.Response, error)
	GetDNSSEC(ctx context.Context, id int) (*poweradmin.ZoneDNSSEC, *poweradmin.Response, error)
	SetDNSSEC(ctx context.Context, id int, enabled bool) (*poweradmin.ZoneDNSSEC, *poweradmin.Response, error)
	ListMetadata(ctx context.Context, zoneID int) ([]*poweradmin.ZoneMetadata, *poweradmin.Response, error)
	GetMetadata(ctx context.Context, zoneID int, kind string) (*poweradmin.ZoneMetadata, *poweradmin.Response, error)
	SetMetadata(ctx context.Context, zoneID int, kind string, values []string) (*poweradmin.Response, error)
	DeleteMetadata(ctx context.Context, zoneID int, kind string) (*poweradmin.Response, error)
	CreateWithResult(ctx context.Context, opts poweradmin.ZoneCreateOpts) (*poweradmin.ZoneCreateResult, *poweradmin.Response, error)
	ListWithOptions(ctx context.Context, opts poweradmin.ListOptions) ([]*poweradmin.Zone, *poweradmin.Response, error)
	AllWithOptions(ctx context.Context, opts poweradmin.ListOptions) ([]*poweradmin.Zone, error)
}

// RecordClient provides the Record operations used by commands.
type RecordClient interface {
	All(ctx context.Context, zoneID int) ([]*poweradmin.Record, error)
	Create(ctx context.Context, zoneID int, opts poweradmin.RecordCreateOpts) (string, *poweradmin.Response, error)
	Delete(ctx context.Context, zoneID int, recordID string) (*poweradmin.Response, error)
	AllWithComments(ctx context.Context, zoneID int, opts poweradmin.RecordListOptions) ([]*poweradmin.RecordWithComment, error)
	ListWithComments(ctx context.Context, zoneID int, opts poweradmin.RecordListOptions) ([]*poweradmin.RecordWithComment, *poweradmin.Response, error)
	CreateWithComment(ctx context.Context, zoneID int, opts poweradmin.RecordCreateOpts, comment string) (*poweradmin.RecordWithComment, *poweradmin.Response, error)
	UpdateWithComment(ctx context.Context, zoneID int, recordID string, opts poweradmin.RecordUpdateOpts, comment *string) (*poweradmin.RecordWithComment, *poweradmin.Response, error)
}

// UserClient provides the User operations used by commands.
type UserClient interface {
	GetByName(ctx context.Context, username string) (*poweradmin.User, *poweradmin.Response, error)
	GetByID(ctx context.Context, id int) (*poweradmin.User, *poweradmin.Response, error)
	All(ctx context.Context) ([]*poweradmin.User, error)
	Create(ctx context.Context, opts poweradmin.UserCreateOpts) (int, *poweradmin.Response, error)
	Update(ctx context.Context, id int, opts poweradmin.UserUpdateOpts) (*poweradmin.User, *poweradmin.Response, error)
	Delete(ctx context.Context, id int, opts poweradmin.UserDeleteOpts) (int, *poweradmin.Response, error)
	SetPermissionTemplate(ctx context.Context, id, permTemplID int) (*poweradmin.Response, error)
	ListWithOptions(ctx context.Context, opts poweradmin.ListOptions) ([]*poweradmin.User, *poweradmin.Response, error)
	AllWithOptions(ctx context.Context, opts poweradmin.ListOptions) ([]*poweradmin.User, error)
}

// GroupClient provides the Group operations used by commands.
type GroupClient interface {
	GetByName(ctx context.Context, name string) (*poweradmin.Group, *poweradmin.Response, error)
	GetByID(ctx context.Context, id int) (*poweradmin.Group, *poweradmin.Response, error)
	All(ctx context.Context) ([]*poweradmin.Group, error)
	Create(ctx context.Context, opts poweradmin.GroupCreateOpts) (int, *poweradmin.Response, error)
	Update(ctx context.Context, id int, opts poweradmin.GroupUpdateOpts) (*poweradmin.Group, *poweradmin.Response, error)
	Delete(ctx context.Context, id int) (*poweradmin.Response, error)
	Members(ctx context.Context, id int) ([]*poweradmin.GroupMember, *poweradmin.Response, error)
	AddMember(ctx context.Context, groupID, userID int) (*poweradmin.Response, error)
	RemoveMember(ctx context.Context, groupID, userID int) (*poweradmin.Response, error)
	Zones(ctx context.Context, id int) ([]*poweradmin.GroupZone, *poweradmin.Response, error)
	AddZone(ctx context.Context, groupID, zoneID int) (*poweradmin.Response, error)
	RemoveZone(ctx context.Context, groupID, zoneID int) (*poweradmin.Response, error)
	ListWithOptions(ctx context.Context, opts poweradmin.ListOptions) ([]*poweradmin.Group, *poweradmin.Response, error)
	AllWithOptions(ctx context.Context, opts poweradmin.ListOptions) ([]*poweradmin.Group, error)
}

// PermissionTemplateClient provides the PermissionTemplate operations used by commands.
type PermissionTemplateClient interface {
	GetByName(ctx context.Context, name string) (*poweradmin.PermissionTemplate, *poweradmin.Response, error)
	GetByID(ctx context.Context, id int) (*poweradmin.PermissionTemplate, *poweradmin.Response, error)
	List(ctx context.Context) ([]*poweradmin.PermissionTemplate, *poweradmin.Response, error)
	Create(ctx context.Context, opts poweradmin.PermissionTemplateOpts) (*poweradmin.PermissionTemplate, *poweradmin.Response, error)
	Update(ctx context.Context, id int, opts poweradmin.PermissionTemplateOpts) (*poweradmin.PermissionTemplate, *poweradmin.Response, error)
	Delete(ctx context.Context, id int) (*poweradmin.Response, error)
	ListWithOptions(ctx context.Context, opts poweradmin.PermissionTemplateListOptions) ([]*poweradmin.PermissionTemplate, *poweradmin.Response, error)
	AllWithOptions(ctx context.Context, opts poweradmin.PermissionTemplateListOptions) ([]*poweradmin.PermissionTemplate, error)
}

// DNSSECClient provides the DNSSEC operations used by commands.
type DNSSECClient interface {
	ListKeys(ctx context.Context, zoneID int) ([]*poweradmin.DNSSECKey, *poweradmin.Response, error)
	AddKey(ctx context.Context, zoneID int, opts poweradmin.DNSSECKeyCreateOpts) (*poweradmin.DNSSECKey, *poweradmin.Response, error)
	SetKeyActive(ctx context.Context, zoneID, keyID int, active bool) (*poweradmin.DNSSECKey, *poweradmin.Response, error)
	DeleteKey(ctx context.Context, zoneID, keyID int) (*poweradmin.Response, error)
	Rectify(ctx context.Context, zoneID int) (*poweradmin.Response, error)
}

// ServerClient provides the Server operations used by commands.
type ServerClient interface {
	Status(ctx context.Context, opts poweradmin.ServerStatusOpts) (*poweradmin.ServerStatus, *poweradmin.Response, error)
}

// RecordWrites exposes the SDK operations for Record commands.
type RecordWrites interface {
	BulkWithResult(ctx context.Context, zoneID int, ops []poweradmin.BulkRecordOperationWithOptions, opts poweradmin.BulkRecordsOpts) (*poweradmin.BulkRecordsReport, *poweradmin.Response, error)
	BulkDryRun(ctx context.Context, zoneID int, ops []poweradmin.BulkRecordOperationWithOptions, opts poweradmin.BulkRecordsOpts) (*poweradmin.BulkRecordsReport, *poweradmin.Response, error)
	IfMatch(tags ...string) poweradmin.ConditionalRecords
}

// RRSetClient exposes the SDK operations for RRSet commands.
type RRSetClient interface {
	Get(ctx context.Context, zoneID int, name, recordType string) (*poweradmin.RRSet, *poweradmin.Response, error)
	ListWithOptions(ctx context.Context, zoneID int, opts poweradmin.RRSetListOptions) ([]*poweradmin.RRSet, *poweradmin.Response, error)
	AllWithOptions(ctx context.Context, zoneID int, opts poweradmin.RRSetListOptions) ([]*poweradmin.RRSet, error)
	DryRun(ctx context.Context, zoneID int, opts poweradmin.RRSetUpsertOpts) (*poweradmin.RRSetDryRunResult, *poweradmin.Response, error)
	Upsert(ctx context.Context, zoneID int, opts poweradmin.RRSetUpsertOpts) (*poweradmin.Response, error)
	Delete(ctx context.Context, zoneID int, name, recordType string) (*poweradmin.Response, error)
	IfMatch(tags ...string) poweradmin.CheckedRRSetWrites
}

// APIKeyTemplateClient extends the generated interface without requiring
// existing SDK mocks to implement partial updates.
type APIKeyTemplateClient interface {
	poweradmin.IAPIKeyTemplateClient
	Patch(context.Context, int, poweradmin.APIKeyTemplatePatch) (*poweradmin.PermissionTemplate, *poweradmin.Response, error)
}
