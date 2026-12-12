package entity

// HistoryGroup is genre history group.
type HistoryGroup string

// Available genre history group.
const (
	Yearly  HistoryGroup = "YEARLY"
	Monthly HistoryGroup = "MONTHLY"
)

// Sort is genre sorting.
type Sort string

// Available genre sorting.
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
