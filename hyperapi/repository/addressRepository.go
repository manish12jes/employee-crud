package repository

import (
	"errors"
	"regexp"
	"strconv"
	"strings"

	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	"github.com/mataharimall/hyperapi/service"
	log "github.com/sirupsen/logrus"
)

func ProcessAddress(params model.Address, suid, address_id string) (*model.UpdateAddressResponse, error) {
	// check credential data
	if strings.TrimSpace(params.Data.Attributes.Label) == "" {
		return nil, errors.New("label parameter is invalid")
	}

	if strings.TrimSpace(params.Data.Attributes.Address) == "" {
		return nil, errors.New("address parameter is invalid")
	}

	if strings.TrimSpace(params.Data.Attributes.Latitude) == "" {
		return nil, errors.New("latitude parameter is invalid")
	}

	if strings.TrimSpace(params.Data.Attributes.Longitude) == "" {
		return nil, errors.New("longitude parameter is invalid")
	}

	if params.Data.Attributes.Phone != "" {
		match, _ := regexp.MatchString("^[0-9]{6,15}$", params.Data.Attributes.Phone)
		if !match {
			return nil, errors.New("phone parameter is invalid")
		}
	}

	if params.Data.Attributes.Fullname == "" {
		return nil, errors.New("name parameter is invalid")
	}

	uid, err := strconv.Atoi(suid)
	if err != nil {
		return nil, errors.New("user_id parameter is invalid")
	}

	// adding or editting the address

	if address_id == "" {
		if address_id, err = service.NewDBHandler().InsertNewAddress(params, uid); err != nil {
			return nil, err
		}
		if address_id == "" {
			helper.Log(log.ErrorLevel, "failed save address "+suid, "ProcessAddress - InsertNewAddress", "inserteing")
			return nil, errors.New("failed save address")
		}
	} else {
		int_address_id, err := strconv.Atoi(address_id)
		if err != nil {
			return nil, errors.New("address_id parameter is invalid")
		}

		if e := service.NewDBHandler().EditAddress(params, uid, int_address_id); e != nil {
			return nil, e
		}
	}

	address, er := service.NewDBHandler().GetAddressByID(address_id, true)
	if er != nil {
		return nil, er
	}

	addr := &model.UpdateAddressResponse{}
	addr.Data.Type = "address"
	addr.Data.ID = address_id
	addr.Data.Attributes.Type = address.Type
	addr.Data.Attributes.Label = address.Label
	addr.Data.Attributes.Fullname = address.Fullname
	addr.Data.Attributes.Address = address.Address
	addr.Data.Attributes.Number = address.Number
	addr.Data.Attributes.Note = address.Note
	addr.Data.Attributes.Latitude = address.Latitude
	addr.Data.Attributes.Longitude = address.Longitude
	addr.Data.Attributes.Phone = address.Phone
	return addr, nil
}

func GetAllAddresses(suid string, offset, limit int, storeID string) (*model.AddressResponse, int, error) {
	uid, err := strconv.Atoi(suid)
	if err != nil {
		return nil, 0, errors.New("user_id parameter is invalid")
	}

	response, err := service.NewDBHandler().GetAddressesByCustID(uid, offset, limit, storeID)
	total, err := service.NewDBHandler().GetTotalAddressesByCustID(uid)
	if err != nil {
		return nil, 0, errors.New(err.Error())
	}
	return response, total, nil
}

func DeleteAddress(suid, address_id string) error {
	uid, err := strconv.Atoi(suid)
	if err != nil {
		return errors.New("user_id parameter should be numeric")
	}

	int_address_id, err := strconv.Atoi(address_id)
	if err != nil {
		return errors.New("address_id parameter should be numeric")
	}

	if err := service.NewDBHandler().DeleteAddress(uid, int_address_id); err != nil {
		return err
	}

	return nil
}
