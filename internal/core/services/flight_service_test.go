package services

import (
	"context"
	"errors"
	"flight-search-aggregation/internal/core/domain"
	"flight-search-aggregation/internal/core/ports"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockProvider struct {
	mock.Mock
}

func (m *MockProvider) Search(ctx context.Context, req domain.SearchRequest) ([]domain.Flight, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]domain.Flight), args.Error(1)
}

func Test_SearchFlights(t *testing.T) {
	type testCase struct {
		name           string
		request        domain.SearchRequest
		mockBehavior   func(m1 *MockProvider, m2 *MockProvider)
		expectedCount  int
		expectedFailed int
		expectError    bool
	}

	tests := []testCase{
		{
			name: "Success",
			request: domain.SearchRequest{
				Origin: "CGK", Destination: "DPS", SortBy: "price", SortOrder: "asc",
				Filters: domain.Filters{},
			},
			mockBehavior: func(m1 *MockProvider, m2 *MockProvider) {
				m1.On("Search", mock.Anything, mock.Anything).Return([]domain.Flight{{ID: "GA1", Price: domain.Price{Amount: 1000000}}}, nil)
				m2.On("Search", mock.Anything, mock.Anything).Return([]domain.Flight{{ID: "LA1", Price: domain.Price{Amount: 900000}}}, nil)
			},
			expectedCount:  2,
			expectedFailed: 0,
			expectError:    false,
		},
		{
			name: "Partial Error",
			request: domain.SearchRequest{
				Origin: "CGK", Destination: "DPS",
				Filters: domain.Filters{},
			},
			mockBehavior: func(m1 *MockProvider, m2 *MockProvider) {
				m1.On("Search", mock.Anything, mock.Anything).Return([]domain.Flight{{ID: "GA1", Price: domain.Price{Amount: 1000000}}}, nil)
				m2.On("Search", mock.Anything, mock.Anything).Return(nil, errors.New("timeout"))
			},
			expectedCount:  1,
			expectedFailed: 1,
			expectError:    false,
		},
		{
			name: "Filter Max Price",
			request: domain.SearchRequest{
				Origin: "CGK", Destination: "DPS",
				Filters: domain.Filters{
					MaxPrice: floatPtr(1500000),
				},
			},
			mockBehavior: func(m1 *MockProvider, m2 *MockProvider) {
				m1.On("Search", mock.Anything, mock.Anything).Return([]domain.Flight{{ID: "GA1", Price: domain.Price{Amount: 2000000}}}, nil)
				m2.On("Search", mock.Anything, mock.Anything).Return([]domain.Flight{{ID: "LA1", Price: domain.Price{Amount: 1000000}}}, nil)
			},
			expectedCount:  1,
			expectedFailed: 0,
			expectError:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			mockP1 := new(MockProvider)
			mockP2 := new(MockProvider)
			tt.mockBehavior(mockP1, mockP2)

			service := NewFlightService([]ports.FlightProvider{mockP1, mockP2})
			resp, err := service.SearchFlights(context.Background(), tt.request)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.expectedCount, len(resp.Results))
			assert.Equal(t, tt.expectedFailed, resp.Metadata.ProvidersFailed)
		})
	}

}

func floatPtr(v float64) *float64 { return &v }
