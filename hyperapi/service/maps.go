package service

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	log "github.com/sirupsen/logrus"
	config "github.com/spf13/viper"
)

func getGoogleApiKey() string {
	return config.GetString("modules.google.api_key")
}

func GetAutocompletesData(keyword string) ([]model.DataIncludedStores, []model.ItemData, error) {

	ctx := "GetAutocompletesData"
	// locations := &model.LocationsResponse{}
	data_location := []model.DataIncludedStores{}
	data_rel_location := []model.ItemData{}

	uriAutocomplete := fmt.Sprintf(model.API_AUTOCOMPLETE, getGoogleApiKey(), keyword)
	Locations := &model.MapsApiAutocompleteRespons{}
	helper.GetJson(uriAutocomplete, Locations)

	if Locations.Status != "OK" {
		err := errors.New("Cannot get data from google location api. " + Locations.Status)
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "Url : "+uriAutocomplete)
		return data_location, data_rel_location, err
	}

	var locID string
	for _, Result := range Locations.Predictions {

		locID = Result.PlaceId
		locationDetail, er := GetDetailLocationData(locID, false)
		if er == nil {
			location := model.DataIncludedStores{}
			location.Type = "location"
			location.ID = locID
			location.Attributes.LocationName = Result.Description

			location.Attributes.Latitude = strconv.FormatFloat(locationDetail.Latitude, 'f', 6, 64)
			location.Attributes.Longitude = strconv.FormatFloat(locationDetail.Longitude, 'f', 6, 64)

			rel_location := model.ItemData{
				Type: "location",
				ID:   locID,
			}

			data_location = append(data_location, location)
			data_rel_location = append(data_rel_location, rel_location)

		}

	}

	return data_location, data_rel_location, nil
}

func GetDirectDetailData(lat, lng string) ([]model.DataIncludedStores, []model.ItemData, error) {

	ctx := "GetDirectDetailData"
	// locations := &model.LocationsResponse{}
	data_location := []model.DataIncludedStores{}
	data_rel_location := []model.ItemData{}
	latlng := lat + "," + lng

	uriGeocode := fmt.Sprintf(model.API_GEOCODE, getGoogleApiKey(), latlng)
	Locations := &model.DataGoogleMapsRespons{}
	helper.GetJson(uriGeocode, Locations)

	if Locations.Status != "OK" {
		err := errors.New("Cannot get data from google location api. " + Locations.Status)
		helper.Log(log.InfoLevel, err.Error(), ctx, "Url : "+uriGeocode)
		return data_location, data_rel_location, err
	}

	if len(Locations.Results) > 0 {
		var locID string
		Result := Locations.Results[0]

		locID = Result.Id
		location := model.DataIncludedStores{}
		location.Type = "location"
		location.ID = locID
		location.Attributes.LocationName = Result.Name
		location.Attributes.Latitude = strconv.FormatFloat(Result.Geometry.Location.Lat, 'f', 6, 64)
		location.Attributes.Longitude = strconv.FormatFloat(Result.Geometry.Location.Lng, 'f', 6, 64)

		rel_location := model.ItemData{
			Type: "location",
			ID:   locID,
		}

		data_location = append(data_location, location)
		data_rel_location = append(data_rel_location, rel_location)

	}

	return data_location, data_rel_location, nil
}

func GetDetailLocationData(locID string, detail bool) (model.LocationDetailAttributes, error) {

	ctx := "GetDetailLocationData"

	LocationAttributes := model.LocationDetailAttributes{}

	uriDetails := fmt.Sprintf(model.API_DETAILS, getGoogleApiKey(), locID)
	Location := &model.MapsApiDetailsRespons{}
	helper.GetJson(uriDetails, Location)

	if Location.Status != "OK" {
		err := errors.New("Cannot get data from google location api. " + Location.Status)
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "Url : "+uriDetails)
		return LocationAttributes, err
	}

	LocationAttributes.LocationName = Location.Result.Name
	LocationAttributes.Address = Location.Result.FormatedAddress
	LocationAttributes.Latitude = Location.Result.Geometry.Location.Lat
	LocationAttributes.Longitude = Location.Result.Geometry.Location.Lng
	LocationAttributes.PlaceId = Location.Result.PlaceId

	if detail {
		for _, Result := range Location.Result.AddressComponents {

			switch Result.Types[0] {
			case model.ZIPCODE:
				LocationAttributes.Zip = Result.ShortName
			case model.COUNTRY:
				LocationAttributes.Country = Result.ShortName
			case model.PROVINCE:
				LocationAttributes.Province = Result.ShortName
			case model.CITY:
				LocationAttributes.City = Result.ShortName
			case model.DISTRICT:
				LocationAttributes.District = Result.ShortName
			}
		}

	}

	return LocationAttributes, nil
}

func GetDetailFromLatLng(Lat, Lng string) (model.LocationDetailAttributes, error) {

	ctx := "GetDetailFromLatLng"
	location := Lat + "," + Lng

	uriNearby := fmt.Sprintf(model.API_NEARBY, getGoogleApiKey(), location)
	Location := &model.MapsApiNearbyRespons{}
	locationDetail := model.LocationDetailAttributes{}
	helper.GetJson(uriNearby, Location)

	if Location.Status != "OK" {
		err := errors.New("Cannot get data from google location api. " + Location.Status)
		helper.Log(log.InfoLevel, err.Error(), ctx, "Url : "+uriNearby)
		return locationDetail, err
	}

	Result := Location.Results[0]
	locationDetail, _ = GetDetailLocationData(Result.PlaceID, true)

	return locationDetail, nil
}
