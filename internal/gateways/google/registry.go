package google

import "assess/internal/store"

type SheetRegistry struct {
	store *store.Store
}

func NewSheetRegistry(
	appStore *store.Store) *SheetRegistry {

	return &SheetRegistry{store: appStore}
}

func (r *SheetRegistry) Student() string {
	return r.store.GetDBFiles().StudentsSpreadsheet
}

func (r *SheetRegistry) Template() string {
	return r.store.GetDBFiles().SBAFolderID
}

func (r *SheetRegistry) Result() string {
	return r.store.GetDBFiles().ResultsSpreadsheet
}
func (r *SheetRegistry) Mock() string {
	return r.store.GetDBFiles().ResultsSpreadsheet
}
