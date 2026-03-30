package dtos






type Createproductdtos struct {
	Pro_name string  `json:"pro_name" binding:"required"`
	Price    float64 `json:"price" binding:"required"`
	Quantity int     `json:"quantity" binding:"required"`
	Category string  `json:"category" binding:"required"`
}
