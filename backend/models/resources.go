package models

// This file describes the "content" tables that share the same CRUD behaviour
// (teachers, administration, activities, sports events, achievements,
// facilities, gallery). A Resource is a whitelist: only the columns listed
// here can ever be read or written through the generic repository, and every
// value is sent to PostgreSQL as a bound parameter — never concatenated.

type FieldType string

const (
	FText     FieldType = "text"     // single-line string
	FLongText FieldType = "longtext" // multi-line string
	FURL      FieldType = "url"      // site path or http(s) URL
	FInt      FieldType = "int"      // nullable integer (also used for foreign keys)
	FBool     FieldType = "bool"
	FDate     FieldType = "date" // YYYY-MM-DD, nullable
	FEnum     FieldType = "enum"
)

type Field struct {
	Name       string    `json:"name"`
	Label      string    `json:"label"`
	Type       FieldType `json:"type"`
	Required   bool      `json:"required,omitempty"`
	Max        int       `json:"max,omitempty"`     // max length for strings, max value for ints
	Min        int       `json:"min,omitempty"`     // min value for ints
	Options    []string  `json:"options,omitempty"` // for enums
	Searchable bool      `json:"-"`                 // included in ?q= text search
	Filterable bool      `json:"-"`                 // can be used as ?field=value
	Default    any       `json:"default,omitempty"`
	Ref        string    `json:"ref,omitempty"` // resource name a foreign key points to (for admin dropdowns)
}

type Resource struct {
	Name         string  `json:"name"`  // URL segment, e.g. "teachers"
	Table        string  `json:"-"`     // SQL table
	Label        string  `json:"label"` // human label
	Fields       []Field `json:"fields"`
	OrderBy      string  `json:"-"` // fixed ORDER BY clause (constant, not user input)
	PublicFilter string  `json:"-"` // extra WHERE for public endpoints (constant)
	TitleField   string  `json:"title_field"`
}

func (r *Resource) Field(name string) (Field, bool) {
	for _, f := range r.Fields {
		if f.Name == name {
			return f, true
		}
	}
	return Field{}, false
}

var (
	ActivityCategories = []string{"debate", "science_fair", "cultural", "art", "quiz", "tour", "literary", "national_day", "scouts", "other"}
	Sports             = []string{"cricket", "football", "volleyball", "badminton", "athletics", "chess", "table_tennis", "annual_sports", "other"}
)

var Resources = map[string]*Resource{
	"teachers": {
		Name: "teachers", Table: "teachers", Label: "Teachers", TitleField: "full_name",
		OrderBy:      "display_order ASC, full_name ASC",
		PublicFilter: "is_active = TRUE",
		Fields: []Field{
			{Name: "full_name", Label: "Full name", Type: FText, Required: true, Max: 120, Searchable: true},
			{Name: "designation", Label: "Designation", Type: FText, Required: true, Max: 80, Searchable: true, Filterable: true},
			{Name: "subject", Label: "Subject", Type: FText, Max: 80, Searchable: true, Filterable: true},
			{Name: "qualification", Label: "Qualification (verified only)", Type: FText, Max: 200},
			{Name: "bio", Label: "Short biography", Type: FLongText, Max: 2000},
			{Name: "photo_url", Label: "Photo", Type: FURL, Max: 300},
			{Name: "joined_year", Label: "Joined (year)", Type: FInt, Min: 1940, Max: 2100},
			{Name: "display_order", Label: "Display order", Type: FInt, Min: 0, Max: 10000, Default: 100},
			{Name: "is_featured", Label: "Featured on homepage", Type: FBool, Filterable: true},
			{Name: "is_active", Label: "Active (visible)", Type: FBool, Default: true},
			{Name: "is_demo", Label: "Demo record", Type: FBool, Filterable: true},
		},
	},
	"administration": {
		Name: "administration", Table: "administration", Label: "Administration", TitleField: "full_name",
		OrderBy:      "display_order ASC, id ASC",
		PublicFilter: "is_active = TRUE",
		Fields: []Field{
			{Name: "full_name", Label: "Full name", Type: FText, Required: true, Max: 120, Searchable: true},
			{Name: "designation", Label: "Designation", Type: FText, Required: true, Max: 120, Searchable: true},
			{Name: "category", Label: "Category", Type: FEnum, Required: true, Filterable: true,
				Options: []string{"head", "assistant_head", "officer", "office_staff", "committee"}},
			{Name: "description", Label: "Short description", Type: FLongText, Max: 2000},
			{Name: "photo_url", Label: "Photo", Type: FURL, Max: 300},
			{Name: "reports_to_id", Label: "Reports to", Type: FInt, Min: 1, Ref: "administration"},
			{Name: "display_order", Label: "Display order", Type: FInt, Min: 0, Max: 10000, Default: 100},
			{Name: "is_active", Label: "Active (visible)", Type: FBool, Default: true},
			{Name: "is_demo", Label: "Demo record", Type: FBool, Filterable: true},
		},
	},
	"activities": {
		Name: "activities", Table: "activities", Label: "Co-curricular Activities", TitleField: "title",
		OrderBy: "event_date DESC NULLS LAST, id DESC",
		Fields: []Field{
			{Name: "title", Label: "Title", Type: FText, Required: true, Max: 200, Searchable: true},
			{Name: "category", Label: "Category", Type: FEnum, Required: true, Filterable: true, Options: ActivityCategories},
			{Name: "description", Label: "Description", Type: FLongText, Max: 5000, Searchable: true},
			{Name: "event_date", Label: "Event date", Type: FDate},
			{Name: "venue", Label: "Venue", Type: FText, Max: 200},
			{Name: "cover_image_url", Label: "Cover image", Type: FURL, Max: 300},
			{Name: "is_featured", Label: "Featured on homepage", Type: FBool, Filterable: true},
			{Name: "is_demo", Label: "Demo record", Type: FBool, Filterable: true},
		},
	},
	"sports": {
		Name: "sports", Table: "sports_events", Label: "Sports Events", TitleField: "title",
		OrderBy: "event_date DESC NULLS LAST, id DESC",
		Fields: []Field{
			{Name: "title", Label: "Title", Type: FText, Required: true, Max: 200, Searchable: true},
			{Name: "sport", Label: "Sport", Type: FEnum, Required: true, Filterable: true, Options: Sports},
			{Name: "description", Label: "Description", Type: FLongText, Max: 5000, Searchable: true},
			{Name: "event_date", Label: "Event date", Type: FDate},
			{Name: "venue", Label: "Venue", Type: FText, Max: 200},
			{Name: "result", Label: "Result", Type: FText, Max: 300},
			{Name: "cover_image_url", Label: "Cover image", Type: FURL, Max: 300},
			{Name: "is_featured", Label: "Featured on homepage", Type: FBool, Filterable: true},
			{Name: "is_demo", Label: "Demo record", Type: FBool, Filterable: true},
		},
	},
	"achievements": {
		Name: "achievements", Table: "achievements", Label: "Student Achievements", TitleField: "title",
		OrderBy: "year DESC NULLS LAST, id DESC",
		Fields: []Field{
			{Name: "title", Label: "Title", Type: FText, Required: true, Max: 200, Searchable: true},
			{Name: "student_name", Label: "Student / team", Type: FText, Max: 120, Searchable: true},
			{Name: "class_name", Label: "Class", Type: FText, Max: 40},
			{Name: "category", Label: "Category", Type: FEnum, Required: true, Filterable: true,
				Options: []string{"academic", "olympiad", "sports", "co_curricular"}},
			{Name: "year", Label: "Year", Type: FInt, Min: 1940, Max: 2100},
			{Name: "description", Label: "Description", Type: FLongText, Max: 2000},
			{Name: "sports_event_id", Label: "Linked sports event", Type: FInt, Min: 1, Ref: "sports", Filterable: true},
			{Name: "activity_id", Label: "Linked activity", Type: FInt, Min: 1, Ref: "activities", Filterable: true},
			{Name: "student_id", Label: "Student record ID (optional)", Type: FInt, Min: 1, Filterable: true},
			{Name: "is_featured", Label: "Featured on homepage", Type: FBool, Filterable: true},
			{Name: "is_demo", Label: "Demo record", Type: FBool, Filterable: true},
		},
	},
	"facilities": {
		Name: "facilities", Table: "facilities", Label: "Facilities", TitleField: "title",
		OrderBy: "display_order ASC, id ASC",
		Fields: []Field{
			{Name: "title", Label: "Title", Type: FText, Required: true, Max: 120, Searchable: true},
			{Name: "description", Label: "Description", Type: FLongText, Max: 2000},
			{Name: "image_url", Label: "Image", Type: FURL, Max: 300},
			{Name: "display_order", Label: "Display order", Type: FInt, Min: 0, Max: 10000, Default: 100},
			{Name: "is_verified", Label: "Verified by public source", Type: FBool},
		},
	},
	"alumni": {
		Name: "alumni", Table: "alumni", Label: "Alumni", TitleField: "full_name",
		OrderBy: "display_order ASC, batch_year ASC NULLS FIRST, id ASC",
		Fields: []Field{
			{Name: "full_name", Label: "Full name", Type: FText, Required: true, Max: 120, Searchable: true},
			{Name: "batch_year", Label: "SSC batch (year)", Type: FInt, Min: 1940, Max: 2100},
			{Name: "profession", Label: "Profession / position", Type: FText, Max: 160, Searchable: true},
			{Name: "description", Label: "Short description", Type: FLongText, Max: 2000},
			{Name: "quote", Label: "Quote (only if they said it)", Type: FText, Max: 300},
			{Name: "photo_url", Label: "Photo", Type: FURL, Max: 300},
			{Name: "source_url", Label: "Source URL", Type: FURL, Max: 300},
			{Name: "display_order", Label: "Display order", Type: FInt, Min: 0, Max: 10000, Default: 100},
			{Name: "is_featured", Label: "Show on homepage", Type: FBool, Default: true, Filterable: true},
			{Name: "is_demo", Label: "Demo record", Type: FBool, Filterable: true},
		},
	},
	"gallery": {
		Name: "gallery", Table: "gallery", Label: "Gallery", TitleField: "title",
		OrderBy: "display_order ASC, id DESC",
		Fields: []Field{
			{Name: "title", Label: "Caption", Type: FText, Max: 200, Searchable: true},
			{Name: "image_url", Label: "Image", Type: FURL, Required: true, Max: 300},
			{Name: "category", Label: "Category", Type: FEnum, Required: true, Filterable: true, Default: "general",
				Options: []string{"campus", "facility", "event", "sports", "activity", "general"}},
			{Name: "activity_id", Label: "Activity", Type: FInt, Min: 1, Ref: "activities", Filterable: true},
			{Name: "sports_event_id", Label: "Sports event", Type: FInt, Min: 1, Ref: "sports", Filterable: true},
			{Name: "source_url", Label: "Original source URL", Type: FURL, Max: 300},
			{Name: "reuse_authorized", Label: "Reuse authorised", Type: FBool},
			{Name: "display_order", Label: "Display order", Type: FInt, Min: 0, Max: 10000, Default: 100},
		},
	},
}

// SchoolInfo describes the single-row school_information table so the same
// validation and scanning code can be reused for the "School Info" editor.
var SchoolInfo = &Resource{
	Name: "school", Table: "school_information", Label: "School Information", TitleField: "name",
	OrderBy: "id",
	Fields: []Field{
		{Name: "name", Label: "School name", Type: FText, Required: true, Max: 150},
		{Name: "name_bn", Label: "Name (Bangla)", Type: FText, Max: 150},
		{Name: "motto", Label: "Motto", Type: FText, Max: 200},
		{Name: "established_year", Label: "Established (year)", Type: FInt, Min: 1800, Max: 2100},
		{Name: "address", Label: "Address", Type: FText, Max: 300},
		{Name: "phone", Label: "Phone", Type: FText, Max: 50},
		{Name: "email", Label: "Email", Type: FText, Max: 120},
		{Name: "website_url", Label: "Official website", Type: FURL, Max: 300},
		{Name: "facebook_url", Label: "Facebook page", Type: FURL, Max: 300},
		{Name: "youtube_url", Label: "YouTube channel", Type: FURL, Max: 300},
		{Name: "map_embed_url", Label: "Google Maps embed URL", Type: FURL, Max: 600},
		{Name: "logo_url", Label: "Logo", Type: FURL, Max: 300},
		{Name: "hero_image_url", Label: "Homepage hero image", Type: FURL, Max: 300},
		{Name: "welcome_title", Label: "Welcome headline", Type: FText, Max: 200},
		{Name: "intro", Label: "Introduction", Type: FLongText, Max: 5000},
		{Name: "history", Label: "History", Type: FLongText, Max: 20000},
		{Name: "milestones", Label: "Milestones (Year :: Event per line)", Type: FLongText, Max: 10000},
		{Name: "mission", Label: "Mission", Type: FLongText, Max: 3000},
		{Name: "vision", Label: "Vision", Type: FLongText, Max: 3000},
		{Name: "philosophy", Label: "Educational philosophy", Type: FLongText, Max: 3000},
		{Name: "campus_info", Label: "Campus information", Type: FLongText, Max: 5000},
		{Name: "academic_environment", Label: "Academic environment", Type: FLongText, Max: 5000},
		{Name: "notable_alumni", Label: "Notable alumni (one per line)", Type: FLongText, Max: 5000},
		{Name: "principal_name", Label: "Headteacher name", Type: FText, Max: 120},
		{Name: "principal_title", Label: "Headteacher title", Type: FText, Max: 120},
		{Name: "principal_photo_url", Label: "Headteacher photo", Type: FURL, Max: 300},
		{Name: "principal_message", Label: "Headteacher's message", Type: FLongText, Max: 5000},
		{Name: "admission_open", Label: "Admission inquiries open", Type: FBool},
		{Name: "admission_intro", Label: "Admission introduction", Type: FLongText, Max: 5000},
		{Name: "admission_eligibility", Label: "Eligibility (one per line)", Type: FLongText, Max: 5000},
		{Name: "admission_classes", Label: "Available classes (one per line)", Type: FLongText, Max: 1000},
		{Name: "admission_procedure", Label: "Procedure steps (one per line)", Type: FLongText, Max: 5000},
		{Name: "admission_documents", Label: "Required documents (one per line)", Type: FLongText, Max: 5000},
		{Name: "admission_dates", Label: "Important dates (Label :: Date per line)", Type: FLongText, Max: 5000},
		{Name: "admission_faqs", Label: "FAQs (Question :: Answer per line)", Type: FLongText, Max: 10000},
		{Name: "disclaimer", Label: "Footer disclaimer", Type: FLongText, Max: 1000},
	},
}
