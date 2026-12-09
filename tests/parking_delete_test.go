package tests

import (
	"fmt"
	"net/http"
	"testing"
	"uuid"

	"github.com/gavv/httpexpect/v2"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"parking/internal/http/dto"
	"parking/internal/lib/api/response"
	"parking/tests/helper"
)

func Test_DeleteParking(t *testing.T) {
	createRequst := dto.ParkingRequest{
		Code:     "77788",
		Capacity: 100,
		Address:  mock.Anything,
	}

	testCases := []struct {
		name           string
		needCreate     bool
		deletedID      string
		expectedStatus int
	}{
		{
			name:           "success",
			needCreate:     true,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "empty ID",
			needCreate:     false,
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "random unexisting ID",
			needCreate:     false,
			deletedID:      uuid.New().String(),
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			e := helper.NewHTTPExpect(t)

			var parkingID string
			if tc.needCreate {
				parking := createParking(t, e, createRequst, http.StatusCreated)
				parkingID = parking.ID.String()
			}
			if tc.deletedID != "" {
				parkingID = tc.deletedID
			}

			deletedID := deleteParking(t, e, parkingID, tc.expectedStatus)

			if tc.expectedStatus < http.StatusBadRequest {
				require.NotNil(t, deletedID)
			}

			parking := getParking(t, e, createRequst.Code, "", http.StatusOK)
			require.Empty(t, parking)
		})
	}
}

func deleteParking(
	t *testing.T,
	e *httpexpect.Expect,
	id string,
	expectedStatus int,
) *uuid.UUID {
	t.Helper()

	req := e.DELETE(fmt.Sprintf("/api/parking/%s", id)).
		Expect().
		Status(expectedStatus)

	// Пустой ID: Gin не находит маршрут.
	if id == "" {
		req.Text()

		return nil
	}

	resp := req.JSON().Object()

	if expectedStatus >= http.StatusBadRequest {
		resp.Value("status").String().IsEqual(response.StatusError)

		return nil
	}

	var deletedID uuid.UUID
	resp.Value("data").Decode(&deletedID)

	return &deletedID
}
