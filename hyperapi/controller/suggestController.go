package controller

import (
	"net/http"

	"github.com/google/jsonapi"
	"github.com/labstack/echo"
	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/repository"
	"github.com/spf13/viper"
)

// GetSuggestion is an iris handler that calls suggestion transformer
func GetSuggestion(c echo.Context) error {
	//response, err := repository.NewSuggestionTransformer().Transform(c.Request().Host, c.Param("prefix"), c.QueryParams())
	es, err := component.NewElastic(viper.GetString("elasticserver.server"))
	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}
	s := repository.NewSuggestions(*es)
	response, err := s.SearchSuggestions(c.Param("prefix"), c.QueryParams())
	if err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}
	rs, err := jsonapi.Marshal(&response)
	if err != nil {
		component.NewAppError(http.StatusInternalServerError, err.Error(), c)
		return nil
	}

	c.JSON(http.StatusOK, rs)
	return nil
}
