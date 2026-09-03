package clustermanagement


// This file holds the request struct for the ListClusters operation.

type ListClustersRequest struct {
	
	Page_ *int
	
	Limit_ *int
	
	Filter_ *string
	
	Orderby_ *string
	
	Apply_ *string
}

