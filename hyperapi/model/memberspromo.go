package model

const (
	LIMIT_SPECIAL_DEAL_PRODUCT = 3
	LIMIT_PROMO_MEMBER_PRODUCT = 6
	PROMO_NEW_MEMBER_DISCLAIMER = "promo_new_member_disclaimer"
)

type MemberPromoPageResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			StoreId 				string `json:"store_id"`
			MemberShipLocationId 	string `json:"membership_location_id"`
			CategoryId 				string `json:"category_id"`
			MemberLocations 		[]MemberShipLocationResponse `json:"membership_locations"`
			FindUs              	PromoWhereToFind  `json:"find_us"`
		} `json:"attributes"`
		Relationships	struct {
			PromoBanners struct {
				Data []ItemData `json:"data"`
			} `json:"main_banners"`
			Catalogues struct {
				Data []ItemData `json:"data"`
			} `json:"catalogues"`
			Koran struct {
				Data []ItemData `json:"data"`
			} `json:"koran"`
			Categories struct {
				Data []ItemData `json:"data"`
			} `json:"categories"`
		} `json:"relationships"`
	} `json:"data"`
	Included []DataIncludedMemberPromo `json:"included"`
	Links    struct {
		Self string `json:"self"`
	} `json:"links"`
}

type DataIncludedMemberPromo struct {
	Type          string                `json:"type"`
	ID            string                `json:"id"`
	Attributes    IncludedAttributes    `json:"attributes"`
	Relationships *ProductRelationships `json:"relationships,omitempty"`
	Links         *Links                `json:"links,omitempty"`
}

type MemberPromoBanner struct {
	Id 						int 	`json:"id"`
	MemberShipLocationId 	int 	`json:"membership_location_id"`
	BannerType 		 		string 	`json:"banner_type"`
	ImageUrl 		 		string 	`json:"image_url"`
	StartTime 		 		string 	`json:"start_time"`
	EndTime 		 		string 	`json:"end_time"`
}

type MemberShipLocationResponse struct {
	ID string `json:"id"`
	Title string `json:"title"`

}

type PromoWhereToFind struct {
	Type 	 		 		string 	`json:"type"`
	Title                   string 	`json:"title"`
	Image    		 		string 	`json:"image"`
}

type MemberLocation struct {
	Type       string `json:"type"`
	ID         string `json:"id"`
	Attributes struct {
		ID 			 string `json:"id"`
		StoreId      string `json:"store_id"`
		LocationName   string `json:"location_name"`
		CategoryId   string `json:"category_id"`
		CreatedTime   string `json:"created_time"`
		ModifiedTime   string `json:"modified_time"`
	} `json:"attributes"`
}

type MemberPromoFindUsPageResponse struct {
	Data struct {
		Type       string `json:"type"`
		Id 		   string `json:"id"` 
		Relationships 	FindUsItemDataRelationships `json:"relationships"`
	} `json:"data"`
	Included []DataIncludedFindUsPage `json:"included"`
	Links    struct {
		Self string `json:"self"`
	} `json:"links"`
}

type FindUsItemDataRelationships struct {
	StoreGroups struct {
		Data []ItemData `json:"data"`
	} `json:"storegroups"`
}

type DataIncludedFindUsPage struct {
	Type          string                			`json:"type"`
	ID            string                			`json:"id"`
	Attributes    FindUsIncludedAttributes    		`json:"attributes"`
	Relationships *FindUsRelationships 				`json:"relationships,omitempty"`
}

type FindUsIncludedAttributes struct {
	Fullcode 		string		`json:"fullcode,omitempty"`
	Title 			string		`json:"title,omitempty"`
	Count 			string		`json:"count,omitempty"`
	ImageUrl 		string		`json:"image_url,omitempty"`
	CtaUrl 			string		`json:"cta_url,omitempty"`
	ImageType 		string		`json:"image_type,omitempty"`
}

type FindUsRelationships struct {
	Brands struct {
		Data []ItemData `json:"data,omitempty"`
	} `json:"brands,omitempty"`
}

type MemberPromoOfferPageResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			UpperColor 		string 	`json:"upper_color"`
			LowerColor 		string 	`json:"lower_color"`
			ImageUrl    	string 	`json:"image_url"`
			DisclaimerUrl 	string 	`json:"disclaimer_url"`
		} `json:"attributes"`
	} `json:"data"`
	Links    struct {
		Self string `json:"self"`
	} `json:"links"`
}

type MemberLocatonsResponse struct {
	Data struct {
		Type          string `json:"type"`
		ID            string `json:"id"`
		Relationships struct {
			ListLocations struct {
				Data []ItemData `json:"data"`
			} `json:"list_locations,omitempty"`
		} `json:"relationships,omitempty"`
	} `json:"data,omitempty"`
	Included []DataIncludedMemberLocatons `json:"included"`
	Links    struct {
		Self string `json:"self"`
	} `json:"links"`
}

type DataIncludedMemberLocatons struct {
	Type       string `json:"type"`
	ID         string `json:"id"`
	Attributes struct {
		Title string `json:"title"`
	} `json:"attributes"`
}