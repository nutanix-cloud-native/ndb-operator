package profileconfiguration


// This file holds the request struct for the ListProfiles operation.

type ListProfilesRequest struct {
	
	Page_ *int
	
	Limit_ *int
	
	Filter_ *string
	
	Orderby_ *string
}

