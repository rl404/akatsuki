package entity

// HistoryGroup is studio history group.
type HistoryGroup string

// Available studio history group.
const (
	Yearly  HistoryGroup = "YEARLY"
	Monthly HistoryGroup = "MONTHLY"
)

// Sort is studio sorting.
type Sort string

// Available studio sorting.
const (
	SortNameAsc    Sort = "NAME"
	SortNameDesc   Sort = "-NAME"
	SortCountAsc   Sort = "COUNT"
	SortCountDesc  Sort = "-COUNT"
	SortMeanAsc    Sort = "MEAN"
	SortMeanDesc   Sort = "-MEAN"
	SortMemberAsc  Sort = "MEMBER"
	SortMemberDesc Sort = "-MEMBER"
)
