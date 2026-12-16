package admin

// Overview e o resumo da plataforma para a tela "Visao geral" do admin
// (GET /api/v1/admin/overview): contadores agregados que o front consumia
// montando na mao a partir de /admin/stores e /admin/categories.
type Overview struct {
	Stores     StoreCounts    `json:"stores"`
	Categories CategoryCounts `json:"categories"`
	Products   ProductCounts  `json:"products"`
	Orders     OrderCounts    `json:"orders"`
	Users      UserCounts     `json:"users"`
}

// StoreCounts conta as lojas por situacao (coluna stores.status) e o total.
type StoreCounts struct {
	Pending   int64 `json:"pending"`
	Active    int64 `json:"active"`
	Suspended int64 `json:"suspended"`
	Rejected  int64 `json:"rejected"`
	Total     int64 `json:"total"`
}

// CategoryCounts conta as categorias ativas e o total (ativas + inativas).
type CategoryCounts struct {
	Active int64 `json:"active"`
	Total  int64 `json:"total"`
}

type ProductCounts struct {
	Total int64 `json:"total"`
}

type OrderCounts struct {
	Total int64 `json:"total"`
}

// UserCounts conta todas as contas (clientes, lojistas e admins).
type UserCounts struct {
	Total int64 `json:"total"`
}
