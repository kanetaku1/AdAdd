package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/kanetaku1/AdAdd/apps/api/internal/label"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// Year
type Year struct {
	ID                    string         `gorm:"type:char(36);primaryKey" json:"id"`
	Name                  string         `gorm:"size:32;not null" json:"name"`
	StartDate             Date           `gorm:"type:date" json:"startDate"`
	EndDate               Date           `gorm:"type:date" json:"endDate"`
	IsActive              bool           `gorm:"not null;default:false" json:"isActive"`
	EditionNumber         *int           `gorm:"column:edition_number" json:"editionNumber"`
	IssuerName            *string        `gorm:"size:255" json:"issuerName"`
	IssuerPostalCode      *string        `gorm:"size:20" json:"issuerPostalCode"`
	IssuerAddressLine1    *string        `gorm:"size:512" json:"issuerAddressLine1"`
	IssuerAddressLine2    *string        `gorm:"size:512" json:"issuerAddressLine2"`
	IssuerEmail           *string        `gorm:"size:255" json:"issuerEmail"`
	BankName              *string        `gorm:"size:255" json:"bankName"`
	BankBranchName        *string        `gorm:"size:255" json:"bankBranchName"`
	BankAccountType       *string        `gorm:"size:64" json:"bankAccountType"`
	BankAccountNumber     *string        `gorm:"size:64" json:"bankAccountNumber"`
	BankAccountHolderName *string        `gorm:"size:255" json:"bankAccountHolderName"`
	CreatedAt             time.Time      `json:"createdAt"`
	UpdatedAt             time.Time      `json:"updatedAt"`
	DeletedAt             gorm.DeletedAt `gorm:"index" json:"-"`
}

func (y *Year) BeforeCreate(tx *gorm.DB) (err error) {
	if y.ID == "" {
		y.ID = uuid.NewString()
	}
	return nil
}

// Company
type Company struct {
	ID                   string         `gorm:"type:char(36);primaryKey" json:"id"`
	CompanyName          string         `gorm:"size:255;not null;unique" json:"companyName"`
	CompanyNameKana      string         `gorm:"size:255" json:"companyNameKana"`
	PostalCode           string         `gorm:"size:20" json:"postalCode"`
	Address              string         `gorm:"size:512" json:"address"`
	PhoneNumber          string         `gorm:"size:64" json:"phoneNumber"`
	Website              string         `gorm:"size:255" json:"website"`
	ContactPersonName    string         `gorm:"size:255" json:"contactPersonName"`
	ContactEmailOrForm   string         `gorm:"size:512" json:"contactEmailOrForm"`
	FirstSponsorshipYear string         `gorm:"size:16" json:"firstSponsorshipYear"`
	Memo                 string         `gorm:"type:text" json:"memo"`
	CreatedAt            time.Time      `json:"createdAt"`
	UpdatedAt            time.Time      `json:"updatedAt"`
	DeletedAt            gorm.DeletedAt `gorm:"index" json:"-"`
}

func (c *Company) BeforeCreate(tx *gorm.DB) (err error) {
	if c.ID == "" {
		c.ID = uuid.NewString()
	}
	return nil
}

// YearlyCompany
type YearlyCompany struct {
	ID                 string         `gorm:"type:char(36);primaryKey" json:"id"`
	YearID             string         `gorm:"type:char(36);not null;index" json:"yearId"`
	CompanyID          string         `gorm:"type:char(36);not null;index" json:"companyId"`
	CompanyStatus      string         `gorm:"size:32" json:"companyStatus"`
	Phase              string         `gorm:"size:32" json:"phase"`
	Progress           string         `gorm:"size:32" json:"progress"`
	PostalCode         string         `gorm:"size:20" json:"postalCode"`
	Address            string         `gorm:"size:512" json:"address"`
	PhoneNumber        string         `gorm:"size:64" json:"phoneNumber"`
	Website            string         `gorm:"size:255" json:"website"`
	ContactPersonName  string         `gorm:"size:255" json:"contactPersonName"`
	ContactEmailOrForm string         `gorm:"size:512" json:"contactEmailOrForm"`
	Memo               string         `gorm:"type:text" json:"memo"`
	Notes              string         `gorm:"type:text" json:"notes"`
	CreatedAt          time.Time      `json:"createdAt"`
	UpdatedAt          time.Time      `json:"updatedAt"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"-"`
}

func (y *YearlyCompany) BeforeCreate(tx *gorm.DB) (err error) {
	if y.ID == "" {
		y.ID = uuid.NewString()
	}
	return nil
}

// YearlyCompanyResponse is the returned DTO containing joined fields
type YearlyCompanyResponse struct {
	YearlyCompany
	CompanyName         string           `json:"companyName"`
	CompanyNameKana     string           `json:"companyNameKana"`
	AssignedMemberID    *string          `json:"assignedMemberId"`
	AssignedMemberName  *string          `json:"assignedMemberName"`
	ContractTotalAmount *decimal.Decimal `gorm:"column:contract_total_amount" json:"contractTotalAmount"`
}

// YearlyCompanyFilters holds filter criteria for GET /years/{yearId}/companies
// (spec/api.md#List Yearly Companies).
type YearlyCompanyFilters struct {
	Keyword        string
	CompanyStatus  string
	Phase          string
	AssigneeUserID string
	AdvisorUserID  string
	Progress       string
	HasContract    *bool
}

// SponsorshipContract
type SponsorshipContract struct {
	ID              string          `gorm:"type:char(36);primaryKey" json:"id"`
	YearlyCompanyID string          `gorm:"type:char(36);not null;uniqueIndex" json:"yearlyCompanyId"`
	ContractDate    *Date           `json:"contractDate"`
	TotalAmount     decimal.Decimal `json:"totalAmount"`
	Remarks         string          `gorm:"type:text" json:"remarks"`
	CreatedAt       time.Time       `json:"createdAt"`
	UpdatedAt       time.Time       `json:"updatedAt"`
	DeletedAt       gorm.DeletedAt  `gorm:"index" json:"-"`
}

func (s *SponsorshipContract) BeforeCreate(tx *gorm.DB) (err error) {
	if s.ID == "" {
		s.ID = uuid.NewString()
	}
	return nil
}

// SponsorshipMenu (master per Year)
type SponsorshipMenu struct {
	ID                 string          `gorm:"type:char(36);primaryKey" json:"id"`
	YearID             string          `gorm:"type:char(36);not null;index" json:"yearId"`
	Name               string          `gorm:"size:255;not null" json:"name"`
	DefaultPrice       decimal.Decimal `json:"defaultPrice"`
	RequiresSubmission bool            `gorm:"not null;default:false" json:"requiresSubmission"`
	IsActive           bool            `gorm:"not null;default:true" json:"isActive"`
	MaxQuantity        *int            `json:"maxQuantity"`
	CreatedAt          time.Time       `json:"createdAt"`
	UpdatedAt          time.Time       `json:"updatedAt"`
	DeletedAt          gorm.DeletedAt  `gorm:"index" json:"-"`
}

func (m *SponsorshipMenu) BeforeCreate(tx *gorm.DB) (err error) {
	if m.ID == "" {
		m.ID = uuid.NewString()
	}
	return nil
}

// ContractMenu
type ContractMenu struct {
	ID                 string          `gorm:"type:char(36);primaryKey" json:"id"`
	ContractID         string          `gorm:"type:char(36);not null;index" json:"contractId"`
	SponsorshipMenuID  string          `gorm:"type:char(36);not null;index" json:"sponsorshipMenuId"`
	Quantity           int             `gorm:"not null;default:1" json:"quantity"`
	UnitPrice          decimal.Decimal `json:"unitPrice"`
	IsGoodsSponsorship bool            `gorm:"not null;default:false" json:"isGoodsSponsorship"`
	// ProductionType is nil when the Sponsorship Menu does not require
	// submission (spec/model.md#ContractMenuProductionType).
	ProductionType       *string                  `gorm:"size:32" json:"productionType"`
	ProductionDepartment *string                  `gorm:"size:32" json:"productionDepartment"`
	Status               string                   `gorm:"size:32" json:"status"`
	DriveFolderID        string                   `gorm:"size:512" json:"driveFolderId"`
	SubmittedAt          *time.Time               `json:"submittedAt"`
	Remarks              string                   `gorm:"type:text" json:"remarks"`
	CreatedAt            time.Time                `json:"createdAt"`
	UpdatedAt            time.Time                `json:"updatedAt"`
	DeletedAt            gorm.DeletedAt           `gorm:"index" json:"-"`
	Files                []ContractMenuDriveFile  `gorm:"foreignKey:ContractMenuID" json:"files"`
	Submissions          []ContractMenuSubmission `gorm:"foreignKey:ContractMenuID" json:"-"`
	FileCount            int                      `gorm:"-" json:"fileCount"`
	IsSubmitted          bool                     `gorm:"-" json:"isSubmitted"`
	CurrentSubmission    *ContractMenuSubmission  `gorm:"-" json:"currentSubmission"`
	ReviewIndicator      string                   `gorm:"-" json:"reviewIndicator"`
	DriveURL             *string                  `gorm:"-" json:"driveUrl"`
	DriveFileName        *string                  `gorm:"-" json:"driveFileName"`
	AllowUpload          bool                     `gorm:"-" json:"allowUpload"`
	AllowDelete          bool                     `gorm:"-" json:"allowDelete"`
	AllowReview          bool                     `gorm:"-" json:"allowReview"`
	AllowStatusChange    bool                     `gorm:"-" json:"allowStatusChange"`
	ActiveYear           bool                     `gorm:"-" json:"-"`
}

func (cm *ContractMenu) BeforeCreate(tx *gorm.DB) (err error) {
	if cm.ID == "" {
		cm.ID = uuid.NewString()
	}
	return nil
}

// PrepareFileSummary derives submission and legacy compatibility fields from
// active Drive references. Repositories call it after preloading Files.
func (cm *ContractMenu) PrepareFileSummary() {
	cm.FileCount = len(cm.Files)
	cm.IsSubmitted = cm.FileCount > 0
	cm.DriveURL = nil
	cm.DriveFileName = nil
	if cm.IsSubmitted {
		cm.DriveURL = &cm.Files[0].DriveURL
		cm.DriveFileName = &cm.Files[0].DriveFileName
	}
	cm.ReviewIndicator = "NONE"
	if len(cm.Submissions) > 0 {
		cm.CurrentSubmission = &cm.Submissions[len(cm.Submissions)-1]
		if cm.CurrentSubmission.ReviewStatus == "PENDING" {
			cm.ReviewIndicator = "UNREVIEWED"
		} else {
			cm.ReviewIndicator = "REVIEWED"
		}
	}
}

// ContractMenuDriveFile is metadata for one file whose body lives in Google
// Drive. Soft-deleted rows are excluded from submission state and API lists.
type ContractMenuDriveFile struct {
	ID             string         `gorm:"type:char(36);primaryKey" json:"id"`
	ContractMenuID string         `gorm:"type:char(36);not null;index" json:"contractMenuId"`
	SubmissionID   *string        `gorm:"type:char(36);index" json:"submissionId"`
	UploadedByID   *string        `gorm:"type:char(36);index" json:"uploadedById"`
	DriveFileID    *string        `gorm:"size:255;index" json:"driveFileId"`
	DriveURL       string         `gorm:"size:1024;not null" json:"driveUrl"`
	DriveFileName  string         `gorm:"size:1024;not null" json:"driveFileName"`
	CreatedAt      time.Time      `json:"createdAt"`
	UpdatedAt      time.Time      `json:"updatedAt"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

type ContractMenuSubmission struct {
	ID                 string                   `gorm:"type:char(36);primaryKey" json:"id"`
	ContractMenuID     string                   `gorm:"type:char(36);not null;index" json:"contractMenuId"`
	Kind               string                   `gorm:"size:32;not null" json:"kind"`
	SubmissionSequence int                      `gorm:"not null" json:"sequence"`
	SubmittedByID      *string                  `gorm:"type:char(36)" json:"submittedById"`
	SubmittedAt        time.Time                `json:"submittedAt"`
	ReviewedByID       *string                  `gorm:"type:char(36)" json:"reviewedById"`
	ReviewedAt         *time.Time               `json:"reviewedAt"`
	ReviewStatus       string                   `gorm:"size:32;not null" json:"reviewStatus"`
	ReviewNote         *string                  `gorm:"type:text" json:"reviewNote"`
	CreatedAt          time.Time                `json:"createdAt"`
	UpdatedAt          time.Time                `json:"updatedAt"`
	Files              []ContractMenuDriveFile  `gorm:"foreignKey:SubmissionID" json:"files,omitempty"`
	Reviews            []ContractMenuFileReview `gorm:"foreignKey:SubmissionID" json:"reviews,omitempty"`
}

func (s *ContractMenuSubmission) BeforeCreate(tx *gorm.DB) error {
	if s.ID == "" {
		s.ID = uuid.NewString()
	}
	return nil
}

type ContractMenuFileReview struct {
	ID                      string                       `gorm:"type:char(36);primaryKey" json:"id"`
	SubmissionID            string                       `gorm:"type:char(36);not null;index" json:"submissionId"`
	ContractMenuDriveFileID string                       `gorm:"type:char(36);not null;index" json:"fileId"`
	ReviewerID              *string                      `gorm:"type:char(36)" json:"reviewerId"`
	Result                  string                       `gorm:"size:32;not null" json:"result"`
	ReviewedAt              time.Time                    `json:"reviewedAt"`
	CreatedAt               time.Time                    `json:"createdAt"`
	Items                   []ContractMenuFileReviewItem `gorm:"foreignKey:ReviewID" json:"items"`
}

func (r *ContractMenuFileReview) BeforeCreate(tx *gorm.DB) error {
	if r.ID == "" {
		r.ID = uuid.NewString()
	}
	return nil
}

type ContractMenuFileReviewItem struct {
	ID        string    `gorm:"type:char(36);primaryKey" json:"id"`
	ReviewID  string    `gorm:"type:char(36);not null;index" json:"reviewId"`
	ItemCode  string    `gorm:"size:64;not null" json:"itemCode"`
	Label     string    `gorm:"size:255;not null" json:"label"`
	Result    string    `gorm:"size:32;not null" json:"result"`
	CreatedAt time.Time `json:"createdAt"`
}

func (i *ContractMenuFileReviewItem) BeforeCreate(tx *gorm.DB) error {
	if i.ID == "" {
		i.ID = uuid.NewString()
	}
	return nil
}

type ContractMenuWorkflowEvent struct {
	ID                      string          `gorm:"type:char(36);primaryKey" json:"id"`
	ContractMenuID          string          `gorm:"type:char(36);not null;index" json:"contractMenuId"`
	SubmissionID            *string         `gorm:"type:char(36)" json:"submissionId"`
	ContractMenuDriveFileID *string         `gorm:"type:char(36)" json:"fileId"`
	EventType               string          `gorm:"size:64;not null" json:"eventType"`
	ActorID                 *string         `gorm:"type:char(36)" json:"actorId"`
	ActorName               *string         `gorm:"column:actor_name;->" json:"actorName"`
	Details                 json.RawMessage `gorm:"type:json" json:"details"`
	CreatedAt               time.Time       `json:"createdAt"`
}

func (e *ContractMenuWorkflowEvent) BeforeCreate(tx *gorm.DB) error {
	if e.ID == "" {
		e.ID = uuid.NewString()
	}
	return nil
}

func (f *ContractMenuDriveFile) BeforeCreate(tx *gorm.DB) error {
	if f.ID == "" {
		f.ID = uuid.NewString()
	}
	return nil
}

// ContractMenuResponse is the returned DTO containing joined fields
type ContractMenuResponse struct {
	ContractMenu
	CompanyName         string  `gorm:"column:company_name" json:"companyName"`
	YearlyCompanyID     string  `gorm:"column:yearly_company_id" json:"yearlyCompanyId"`
	AssignedMemberID    *string `gorm:"column:assigned_member_id" json:"assignedMemberId"`
	AssignedMemberName  *string `gorm:"column:assigned_member_name" json:"assignedMemberName"`
	SponsorshipMenuName string  `gorm:"column:sponsorship_menu_name" json:"sponsorshipMenuName"`
}

// Payment
type Payment struct {
	ID                  string           `gorm:"type:char(36);primaryKey" json:"id"`
	ContractID          string           `gorm:"type:char(36);not null;uniqueIndex" json:"contractId"`
	Amount              decimal.Decimal  `json:"amount"`
	ReceivedAmount      *decimal.Decimal `gorm:"type:decimal(15,2)" json:"receivedAmount"`
	Remarks             string           `gorm:"type:text" json:"remarks"`
	Status              string           `gorm:"size:32" json:"status"`
	ConfirmedAt         *time.Time       `json:"confirmedAt"`
	ConfirmedByID       *string          `gorm:"type:char(36)" json:"confirmedById"`
	CreatedAt           time.Time        `json:"createdAt"`
	UpdatedAt           time.Time        `json:"updatedAt"`
	DeletedAt           gorm.DeletedAt   `gorm:"index" json:"-"`
	ReceivedAmountGiven bool             `gorm:"-" json:"-"`
	RemarksGiven        bool             `gorm:"-" json:"-"`
}

func (p *Payment) BeforeCreate(tx *gorm.DB) (err error) {
	if p.ID == "" {
		p.ID = uuid.NewString()
	}
	return nil
}

// PaymentResponse is the returned DTO for cross-contract views (List Payments
// Across a Year), joined with fields not on Payment itself
// (spec/api.md#List Payments Across a Year).
type PaymentResponse struct {
	Payment
	CompanyName        string  `gorm:"column:company_name" json:"companyName"`
	CompanyNameKana    string  `gorm:"column:company_name_kana" json:"companyNameKana"`
	YearlyCompanyID    string  `gorm:"column:yearly_company_id" json:"yearlyCompanyId"`
	AssignedMemberName *string `gorm:"column:assigned_member_name" json:"assignedMemberName"`
	ConfirmedByName    *string `gorm:"column:confirmed_by_name" json:"confirmedByName"`
}

// PaymentDetailResponse is the returned DTO for single-contract payment status
// (spec/api.md#Get Payment Status).
type PaymentDetailResponse struct {
	Payment
	ConfirmedByName *string `gorm:"column:confirmed_by_name" json:"confirmedByName"`
}

// CompanyAssignment (table: assignments) — 0..1 per YearlyCompany
type CompanyAssignment struct {
	ID              string         `gorm:"type:char(36);primaryKey" json:"id"`
	YearlyCompanyID string         `gorm:"type:char(36);not null;uniqueIndex:ux_assignment_yearly_company" json:"yearlyCompanyId"`
	UserID          string         `gorm:"type:char(36);not null;index" json:"userId"`
	AssignedAt      time.Time      `json:"assignedAt"`
	CreatedAt       time.Time      `json:"createdAt"`
	UpdatedAt       time.Time      `json:"updatedAt"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

func (CompanyAssignment) TableName() string { return "assignments" }

func (a *CompanyAssignment) BeforeCreate(tx *gorm.DB) (err error) {
	if a.ID == "" {
		a.ID = uuid.NewString()
	}
	return nil
}

// AdvisorAssignment — multiple Advisors per Member per Year; unique (yearId, memberId, advisorId)
type AdvisorAssignment struct {
	ID         string         `gorm:"type:char(36);primaryKey" json:"id"`
	YearID     string         `gorm:"type:char(36);not null;uniqueIndex:ux_advisor_year_member_advisor" json:"yearId"`
	AdvisorID  string         `gorm:"type:char(36);not null;uniqueIndex:ux_advisor_year_member_advisor" json:"advisorId"`
	MemberID   string         `gorm:"type:char(36);not null;uniqueIndex:ux_advisor_year_member_advisor" json:"memberId"`
	AssignedAt time.Time      `json:"assignedAt"`
	CreatedAt  time.Time      `json:"createdAt"`
	UpdatedAt  time.Time      `json:"updatedAt"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

func (aa *AdvisorAssignment) BeforeCreate(tx *gorm.DB) (err error) {
	if aa.ID == "" {
		aa.ID = uuid.NewString()
	}
	return nil
}

// ActivityLog is the persistence model (spec/model.md#ActivityLog).
// JSON tags here are unused for the list API — see ActivityLogResponse.
type ActivityLog struct {
	ID              string         `gorm:"type:char(36);primaryKey" json:"id"`
	YearlyCompanyID string         `gorm:"type:char(36);not null;index" json:"yearlyCompanyId"`
	UserID          string         `gorm:"type:char(36);not null;index" json:"userId"`
	Action          string         `gorm:"size:255;not null" json:"action"`
	Description     string         `gorm:"type:text" json:"description"`
	ContactMethod   *string        `gorm:"size:16" json:"contactMethod"`
	NextContactDate *Date          `gorm:"type:date" json:"nextContactDate"`
	CreatedAt       time.Time      `json:"createdAt"`
	UpdatedAt       *time.Time     `json:"updatedAt"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

// ActivityLogResponse is the list DTO (spec/api.md#List Activity Logs).
// Column names stay on the ActivityLog table; JSON names follow the spec.
type ActivityLogResponse struct {
	ID              string     `gorm:"column:id" json:"id"`
	YearlyCompanyID string     `gorm:"column:yearly_company_id" json:"yearlyCompanyId"`
	EventType       string     `gorm:"column:action" json:"eventType"`
	Message         string     `gorm:"column:description" json:"message"`
	ContactMethod   *string    `gorm:"column:contact_method" json:"contactMethod"`
	NextContactDate *Date      `gorm:"column:next_contact_date" json:"nextContactDate"`
	CreatedAt       time.Time  `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt       *time.Time `gorm:"column:updated_at" json:"updatedAt"`
	CreatedByID     string     `gorm:"column:user_id" json:"createdById"`
	CreatedByName   *string    `gorm:"column:created_by_name" json:"createdByName"`
}

func (r *ActivityLogResponse) AfterFind(_ *gorm.DB) error {
	r.EventType = NormalizeEventType(r.EventType)
	r.Message = label.NormalizeActivityMessage(r.Message)
	return nil
}

func (a *ActivityLog) BeforeCreate(tx *gorm.DB) (err error) {
	if a.ID == "" {
		a.ID = uuid.NewString()
	}
	return nil
}

// User
type User struct {
	ID        string         `gorm:"type:char(36);primaryKey" json:"id"`
	StudentID string         `gorm:"size:64" json:"studentId"`
	Name      string         `gorm:"size:255" json:"name"`
	Email     string         `gorm:"size:255;uniqueIndex" json:"email"`
	SlackID   string         `gorm:"size:255" json:"slackId"`
	IsActive  bool           `gorm:"not null;default:true" json:"isActive"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
	if u.ID == "" {
		u.ID = uuid.NewString()
	}
	return nil
}

// UserResponse is the returned DTO for User endpoints — joins the User's
// current Role codes (spec/api.md#Get Current User, #List Users).
type UserResponse struct {
	User
	Roles []string `json:"roles"`
}

// Role — fixed, seeded master data (spec/model.md#Role, spec/domain.md#Role).
// Never created through a user-facing API, only granted to/revoked from
// Users via UserRole.
type Role struct {
	ID        string    `gorm:"type:char(36);primaryKey" json:"id"`
	Code      string    `gorm:"size:64;not null;uniqueIndex" json:"code"`
	Name      string    `gorm:"size:255;not null" json:"name"`
	CreatedAt time.Time `json:"createdAt"`
}

func (r *Role) BeforeCreate(tx *gorm.DB) (err error) {
	if r.ID == "" {
		r.ID = uuid.NewString()
	}
	return nil
}

// UserRole — one Role granted to one User (spec/model.md#UserRole). A User
// may hold any number of Roles; a Role may be held by any number of Users.
type UserRole struct {
	ID         string         `gorm:"type:char(36);primaryKey" json:"id"`
	UserID     string         `gorm:"type:char(36);not null;uniqueIndex:ux_user_role" json:"userId"`
	RoleID     string         `gorm:"type:char(36);not null;uniqueIndex:ux_user_role" json:"roleId"`
	AssignedAt time.Time      `json:"assignedAt"`
	CreatedAt  time.Time      `json:"createdAt"`
	UpdatedAt  time.Time      `json:"updatedAt"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

func (ur *UserRole) BeforeCreate(tx *gorm.DB) (err error) {
	if ur.ID == "" {
		ur.ID = uuid.NewString()
	}
	return nil
}
