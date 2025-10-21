package constants

const (
	MinPasswordLength  = 8
	MaxPasswordLength  = 100
	MinJWTSecretLength = 32
	MinAESKeyLength    = 32
)

const (
	DefaultPort        = "8080"
	DefaultHost        = "0.0.0.0"
	DefaultEnvironment = "development"
)

const (
	DefaultDBHost     = "localhost"
	DefaultDBPort     = "5432"
	DefaultDBUser     = "postgres"
	DefaultDBPassword = "postgres"
	DefaultDBName     = "incident_commander"
	DefaultSSLMode    = "disable"
)

const (
	PriorityLow      = "low"
	PriorityMedium   = "medium"
	PriorityHigh     = "high"
	PriorityCritical = "critical"
)

const (
	StatusOpen       = "open"
	StatusInProgress = "in_progress"
	StatusResolved   = "resolved"
	StatusClosed     = "closed"
)

const (
	RoleOwner  = "owner"
	RoleAdmin  = "admin"
	RoleMember = "member"
	RoleViewer = "viewer"
)

var (
	ValidPriorities = []string{PriorityLow, PriorityMedium, PriorityHigh, PriorityCritical}
	ValidStatuses   = []string{StatusOpen, StatusInProgress, StatusResolved, StatusClosed}
	ValidRoles      = []string{RoleOwner, RoleAdmin, RoleMember, RoleViewer}
)

const (
	DefaultPriority = PriorityMedium
	DefaultStatus   = StatusOpen
	DefaultRole     = RoleViewer
)

const (
	MinTitleLength       = 3
	MaxTitleLength       = 255
	MaxDescriptionLength = 5000
)

const (
	SQLKeywordSelect  = "SELECT"
	SQLKeywordInsert  = "INSERT"
	SQLKeywordUpdate  = "UPDATE"
	SQLKeywordDelete  = "DELETE"
	SQLKeywordDrop    = "DROP"
	SQLKeywordCreate  = "CREATE"
	SQLKeywordAlter   = "ALTER"
	SQLKeywordExec    = "EXEC"
	SQLKeywordExecute = "EXECUTE"
	SQLKeywordUnion   = "UNION"
	ScriptTag         = "SCRIPT"
	ScriptTagOpen     = "<SCRIPT"
	ScriptTagClose    = "SCRIPT>"
	JavaScript        = "JAVASCRIPT:"
	OnError           = "ONERROR"
	OnLoad            = "ONLOAD"
	IframeTag         = "<IFRAME"
	IframeTagClose    = "</IFRAME>"
	ObjectTag         = "<OBJECT"
	ObjectTagClose    = "</OBJECT>"
	OnClick           = "ONCLICK="
	OnMouseOver       = "ONMOUSEOVER="
	OnFocus           = "ONFOCUS="
	OnBlur            = "ONBLUR="
)

var (
	SQLKeywords = []string{
		SQLKeywordSelect, SQLKeywordInsert, SQLKeywordUpdate, SQLKeywordDelete,
		SQLKeywordDrop, SQLKeywordCreate, SQLKeywordAlter, SQLKeywordExec,
		SQLKeywordExecute, SQLKeywordUnion, ScriptTag, ScriptTagOpen, ScriptTagClose,
		JavaScript, OnError, OnLoad,
	}

	DangerousChars = []string{
		"<script", "</script>", "javascript:", "onerror=", "onload=",
		"onclick=", "onmouseover=", "onfocus=", "onblur=",
		"<iframe", "</iframe>", "<object", "</object>",
	}
)
