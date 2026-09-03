package databaseclusters


// This file holds the request struct for the ListDatabaseClusters operation.

type ListDatabaseClustersRequest struct {
	
	Page_ *int
	
	Limit_ *int
	
	Filter_ *string
	
	Orderby_ *string
	
	Apply_ *string
}

