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

//nolint:funlen
func Test_UpdateParking(t *testing.T) {
	createRequst := dto.ParkingRequest{
		Code:     "88887333",
		Capacity: 100,
		Address:  mock.Anything,
	}

	testCases := []struct {
		name           string
		needCreate     bool
		updatedID      string
		updateRequest  *dto.ParkingRequest
		expectedStatus int
	}{
		{
			name:           "success",
			needCreate:     true,
			updateRequest:  &dto.ParkingRequest{Code: "8098555", Capacity: 444, Address: mock.Anything},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "empty ID",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "random unexisting ID",
			updatedID:      uuid.New().String(),
			updateRequest:  &dto.ParkingRequest{Code: "8098555", Capacity: 444, Address: mock.Anything},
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

				t.Cleanup(func() {
					deleteParking(t, e, parkingID, http.StatusOK)
				})
			}
			if tc.updatedID != "" {
				parkingID = tc.updatedID
			}

			updatedID := updateParking(t, e, parkingID, tc.updateRequest, tc.expectedStatus)

			if tc.expectedStatus < http.StatusBadRequest {
				require.NotNil(t, updatedID)
				require.Equal(t, parkingID, updatedID.String())
			}

			if tc.needCreate {
				parking := getParking(t, e, tc.updateRequest.Code, "", http.StatusOK)

				require.Equal(t, parking.Address, tc.updateRequest.Address)
				require.Equal(t, parking.Capacity, tc.updateRequest.Capacity)
				require.Equal(t, parking.Code, tc.updateRequest.Code)
			}
		})
	}
}

func updateParking(
	t *testing.T,
	e *httpexpect.Expect,
	id string,
	request *dto.ParkingRequest,
	expectedStatus int,
) *uuid.UUID {
	t.Helper()

	req := e.PUT(fmt.Sprintf("/api/parking/%s", id))

	if request != nil {
		req = req.WithJSON(request)
	}

	resp := req.Expect().Status(expectedStatus)

	// Пустой ID: Gin не находит маршрут.
	if id == "" {
		resp.Text()

		return nil
	}

	body := resp.JSON().Object()

	if expectedStatus >= http.StatusBadRequest {
		body.Value("status").String().IsEqual(response.StatusError)

		return nil
	}

	var updatedID uuid.UUID
	body.Value("data").Decode(&updatedID)

	return &updatedID
}
