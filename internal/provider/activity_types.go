package provider

// Backlog activity type IDs as documented by Get Recent Updates.
var activityTypeIDs = map[string]int64{
	"issue_created":                  1,
	"issue_updated":                  2,
	"issue_commented":                3,
	"issue_deleted":                  4,
	"wiki_created":                   5,
	"wiki_updated":                   6,
	"wiki_deleted":                   7,
	"shared_file_created":            8,
	"shared_file_updated":            9,
	"shared_file_deleted":            10,
	"subversion_commit":              11,
	"git_push":                       12,
	"git_repository_created":         13,
	"issues_bulk_updated":            14,
	"project_user_added":             15,
	"project_user_removed":           16,
	"comment_notification_added":     17,
	"pull_request_created":           18,
	"pull_request_updated":           19,
	"pull_request_commented":         20,
	"pull_request_deleted":           21,
	"milestone_created":              22,
	"milestone_updated":              23,
	"milestone_deleted":              24,
	"project_group_added":            25,
	"project_group_removed":          26,
	"status_deleted":                 34,
	"issue_dates_bulk_updated":       35,
	"document_created":               36,
	"document_deleted":               37,
	"document_title_updated":         38,
	"document_updated":               39,
	"document_commented":             40,
	"document_comment_updated":       41,
	"document_comment_deleted":       42,
	"document_comment_replied":       43,
	"document_comment_reply_updated": 44,
	"document_comment_reply_deleted": 45,
	"document_attachment_added":      46,
	"issues_bulk_created":            47,
	"documents_bulk_created":         48,
	"document_mentioned":             49,
	"related_issue_added":            50,
	"related_issue_deleted":          51,
}

var activityTypeNames = func() map[int64]string {
	names := make(map[int64]string, len(activityTypeIDs))
	for name, id := range activityTypeIDs {
		names[id] = name
	}
	return names
}()
