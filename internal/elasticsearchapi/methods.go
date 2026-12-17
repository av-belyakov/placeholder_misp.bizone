package elasticsearchapi

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/av-belyakov/placeholder_misp.bizone/internal/supportingfunctions"
)

// Write запись сообщений
func (edb *ElasticsearchDB) Write(msgType, msg string) error {
	if edb.client == nil {
		return errors.New("the client parameters for connecting to the Elasticsearch database are not set correctly")
	}

	msg = supportingfunctions.ReplaceCommaCharacter(msg)

	tn := time.Now()
	buf := bytes.NewReader(fmt.Appendf(nil, `{
		  "datetime": "%s",
		  "type": "%s",
		  "nameRegionalObject": "%s",
		  "message": "%s"
		}`,
		tn.Format(time.RFC3339),
		msgType,
		edb.settings.NameRegionalObject,
		msg,
	))

	res, err := edb.client.Index(fmt.Sprintf("logs.%s_%s_%d", edb.settings.IndexDB, strings.ToLower(tn.Month().String()), tn.Year()), buf)
	if err != nil {
		return supportingfunctions.CustomError(err)
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusCreated || res.StatusCode == http.StatusOK {
		return nil
	}

	response := map[string]any{}
	if err = json.UnmarshalDecode(jsontext.NewDecoder(res.Body), &response); err != nil && err != io.EOF {
		return supportingfunctions.CustomError(err)
	}

	if e, ok := response["error"]; ok {
		return supportingfunctions.CustomError(fmt.Errorf("%s received from module Elsaticsearch: %s", res.Status(), e))
	}

	return nil
}
