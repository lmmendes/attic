package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Organization represents a single organization (tenant)
type Organization struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	Description *string    `json:"description,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"-"`
}

// OrganizationFeatures controls which optional inventory capabilities are
// available to members of an organization. All capabilities default to true.
type OrganizationFeatures struct {
	Locations   bool `json:"locations"`
	Collections bool `json:"collections"`
	Tags        bool `json:"tags"`
	Categories  bool `json:"categories"`
	Attributes  bool `json:"attributes"`
	Conditions  bool `json:"conditions"`
	Warranties  bool `json:"warranties"`
	Plugins     bool `json:"plugins"`
}

// OrganizationSettings holds organization-wide preferences.
type OrganizationSettings struct {
	Currency string `json:"currency"` // ISO 4217 code of every asset price; amounts are never converted
}

// UserRole represents the user's role in the system
type UserRole string

const (
	UserRoleUser  UserRole = "user"
	UserRoleAdmin UserRole = "admin"
)

// User represents an authenticated user
type User struct {
	ID             uuid.UUID  `json:"id"`
	OrganizationID uuid.UUID  `json:"organization_id"`
	OIDCSubject    *string    `json:"oidc_subject,omitempty"`
	Email          string     `json:"email"`
	DisplayName    *string    `json:"display_name,omitempty"`
	PasswordHash   *string    `json:"-"`
	Role           UserRole   `json:"role"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	DeletedAt      *time.Time `json:"-"`
}

// IsAdmin returns true if the user has admin role
func (u *User) IsAdmin() bool {
	return u.Role == UserRoleAdmin
}

// HasPassword returns true if the user has a password set
func (u *User) HasPassword() bool {
	return u.PasswordHash != nil && *u.PasswordHash != ""
}

// Condition represents an asset condition (e.g., NEW, GOOD, FAIR)
type Condition struct {
	ID             uuid.UUID  `json:"id"`
	OrganizationID uuid.UUID  `json:"organization_id"`
	Code           string     `json:"code"`
	Label          string     `json:"label"`
	Description    *string    `json:"description,omitempty"`
	SortOrder      int        `json:"sort_order"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	DeletedAt      *time.Time `json:"-"`
}

// Category represents an asset category (hierarchical)
type Category struct {
	ID             uuid.UUID  `json:"id"`
	OrganizationID uuid.UUID  `json:"organization_id"`
	ParentID       *uuid.UUID `json:"parent_id,omitempty"`
	PluginID       *string    `json:"plugin_id,omitempty"` // nil = user-created, non-nil = plugin-managed
	Name           string     `json:"name"`
	Description    *string    `json:"description,omitempty"`
	Icon           *string    `json:"icon,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	DeletedAt      *time.Time `json:"-"`

	// Populated by queries
	Children   []Category          `json:"children,omitempty"`
	Attributes []CategoryAttribute `json:"attributes,omitempty"`
}

// AttributeDataType represents the data type of an attribute
type AttributeDataType string

const (
	AttributeTypeString  AttributeDataType = "string"
	AttributeTypeNumber  AttributeDataType = "number"
	AttributeTypeBoolean AttributeDataType = "boolean"
	AttributeTypeText    AttributeDataType = "text"
	AttributeTypeDate    AttributeDataType = "date"
	AttributeTypeSelect  AttributeDataType = "select"
	AttributeTypeURL     AttributeDataType = "url"
)

type AttributeOption struct {
	ID        uuid.UUID `json:"id"`
	Label     string    `json:"label"`
	Value     string    `json:"value"`
	SortOrder int       `json:"sort_order"`
}

// Attribute represents a reusable attribute definition (organization-level)
type Attribute struct {
	ID             uuid.UUID         `json:"id"`
	OrganizationID uuid.UUID         `json:"organization_id"`
	PluginID       *string           `json:"plugin_id,omitempty"` // nil = user-defined/reusable, non-nil = plugin-owned
	Name           string            `json:"name"`
	Key            string            `json:"key"`
	DataType       AttributeDataType `json:"data_type"`
	SelectionMode  string            `json:"selection_mode,omitempty"`
	Options        []AttributeOption `json:"options,omitempty"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
	DeletedAt      *time.Time        `json:"-"`
}

// CategoryAttribute represents the relationship between a category and an attribute
type CategoryAttribute struct {
	ID          uuid.UUID `json:"id"`
	CategoryID  uuid.UUID `json:"category_id"`
	AttributeID uuid.UUID `json:"attribute_id"`
	Required    bool      `json:"required"`
	SortOrder   int       `json:"sort_order"`
	CreatedAt   time.Time `json:"created_at"`
	Inherited   bool      `json:"inherited,omitempty"`

	// Populated by queries
	Attribute *Attribute `json:"attribute,omitempty"`
}

// Location represents a physical location (hierarchical)
type Location struct {
	ID             uuid.UUID  `json:"id"`
	OrganizationID uuid.UUID  `json:"organization_id"`
	ParentID       *uuid.UUID `json:"parent_id,omitempty"`
	Name           string     `json:"name"`
	Description    *string    `json:"description,omitempty"`
	Icon           *string    `json:"icon,omitempty"`
	PhotoKey       *string    `json:"-"`
	PhotoURL       *string    `json:"photo_url,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	DeletedAt      *time.Time `json:"-"`

	// Populated by queries
	Children []Location `json:"children,omitempty"`
}

// LocationPhoto is an individual image in a location gallery.
type LocationPhoto struct {
	ID         uuid.UUID `json:"id"`
	LocationID uuid.UUID `json:"location_id"`
	FileKey    string    `json:"-"`
	FileName   string    `json:"file_name"`
	IsCover    bool      `json:"is_cover"`
	CreatedAt  time.Time `json:"created_at"`
	URL        string    `json:"url"`
}

// Collection groups assets independently of their category and storage location.
type Collection struct {
	ID             uuid.UUID `json:"id"`
	OrganizationID uuid.UUID `json:"organization_id"`
	Name           string    `json:"name"`
	Description    *string   `json:"description,omitempty"`
	Icon           string    `json:"icon"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	AssetCount     int       `json:"asset_count"`
}

// Asset represents a tracked item
type AssetReference struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type ContainmentSummary struct {
	TotalValue         float64 `json:"total_value"`
	UnpricedAssetCount int     `json:"unpriced_asset_count"`
}

type Asset struct {
	ContainmentPath    []AssetReference    `json:"containment_path,omitempty"`
	ChildCount         int                 `json:"child_count"`
	ParentID           *uuid.UUID          `json:"parent_id"`
	Parent             *AssetReference     `json:"parent,omitempty"`
	ContainmentSummary *ContainmentSummary `json:"containment_summary,omitempty"`
	ParentProvided     bool                `json:"-"`
	LocationProvided   bool                `json:"-"`
	PreserveLocation   bool                `json:"-"`
	AddChildIDs        []uuid.UUID         `json:"-"`
	RemoveChildIDs     []uuid.UUID         `json:"-"`
	ID                 uuid.UUID           `json:"id"`
	OrganizationID     uuid.UUID           `json:"organization_id"`
	CategoryID         *uuid.UUID          `json:"category_id,omitempty"`
	LocationID         *uuid.UUID          `json:"location_id,omitempty"`
	ConditionID        *uuid.UUID          `json:"condition_id,omitempty"`
	CollectionID       *uuid.UUID          `json:"-"` // Legacy storage field; new memberships use asset_collections.
	CollectionIDs      []uuid.UUID         `json:"collection_ids"`
	Collections        []Collection        `json:"collections"`
	TagIDs             []uuid.UUID         `json:"tag_ids"`
	MainAttachmentID   *uuid.UUID          `json:"main_attachment_id,omitempty"`
	Name               string              `json:"name"`
	Description        *string             `json:"description,omitempty"`
	Quantity           int                 `json:"quantity"`
	Attributes         json.RawMessage     `json:"attributes"`
	PurchaseAt         *time.Time          `json:"purchase_at,omitempty"`
	PurchasePrice      *float64            `json:"purchase_price,omitempty"`
	PurchaseNote       *string             `json:"purchase_note,omitempty"`
	Notes              *string             `json:"notes,omitempty"`              // User personal notes about the asset
	ImportPluginID     *string             `json:"import_plugin_id,omitempty"`   // Plugin that imported this asset
	ImportExternalID   *string             `json:"import_external_id,omitempty"` // External ID for re-fetching
	CreatedAt          time.Time           `json:"created_at"`
	UpdatedAt          time.Time           `json:"updated_at"`
	DeletedAt          *time.Time          `json:"-"`

	// On update, preserve the stored quantity when the request omitted it.
	PreserveQuantity bool `json:"-"`

	// Populated by queries
	Category       *Category   `json:"category,omitempty"`
	Location       *Location   `json:"location,omitempty"`
	Condition      *Condition  `json:"condition,omitempty"`
	Tags           []Tag       `json:"tags,omitempty"`
	Warranty       *Warranty   `json:"warranty,omitempty"`
	MainAttachment *Attachment `json:"main_attachment,omitempty"`
	NewTagNames    []string    `json:"-"`
}

// Tag represents a free-form tag
type Tag struct {
	ID             uuid.UUID `json:"id"`
	OrganizationID uuid.UUID `json:"organization_id"`
	Name           string    `json:"name"`
	Description    *string   `json:"description,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	AssetCount     int       `json:"asset_count"`
}

// Warranty represents warranty information for an asset
type Warranty struct {
	ID           uuid.UUID  `json:"id"`
	AssetID      uuid.UUID  `json:"asset_id"`
	PolicyNumber *string    `json:"policy_number,omitempty"`
	Provider     *string    `json:"provider,omitempty"`
	StartDate    *time.Time `json:"start_date,omitempty"`
	EndDate      *time.Time `json:"end_date,omitempty"`
	Notes        *string    `json:"notes,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// Attachment represents a file attached to an asset
type Attachment struct {
	ID          uuid.UUID  `json:"id"`
	AssetID     uuid.UUID  `json:"asset_id"`
	UploadedBy  *uuid.UUID `json:"uploaded_by,omitempty"`
	FileKey     string     `json:"file_key"`
	FileName    string     `json:"file_name"`
	FileSize    int64      `json:"file_size"`
	ContentType *string    `json:"content_type,omitempty"`
	Description *string    `json:"description,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

// AssetEvent represents a user-managed entry in an asset's history.
type AssetEvent struct {
	ID          uuid.UUID `json:"id"`
	AssetID     uuid.UUID `json:"asset_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Icon        string    `json:"icon"`
	OccurredAt  time.Time `json:"occurred_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
