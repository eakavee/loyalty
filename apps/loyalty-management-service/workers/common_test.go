package workers_test

import (
	"oolio/loyalty-management-service/workers"
	"os"
	"testing"
)

func TestGetEventSubjectWithPrefix(t *testing.T) {
	tests := []struct {
		name        string
		event       string
		eventPrefix string
		expected    string
	}{
		{
			name:        "with default prefix when env not set",
			event:       "test.event",
			eventPrefix: "",
			expected:    "Loyalty.default.test.event",
		},
		{
			name:        "with custom prefix from env",
			event:       "test.event",
			eventPrefix: "prod",
			expected:    "Loyalty.prod.test.event",
		},
		{
			name:        "with loyalty prefix in event",
			event:       "loyalty.test.event",
			eventPrefix: "prod",
			expected:    "Loyalty.prod.test.event",
		},
		{
			name:        "with Loyalty capitalized prefix in event",
			event:       "Loyalty.test.event",
			eventPrefix: "prod",
			expected:    "Loyalty.prod.test.event",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.eventPrefix != "" {
				os.Setenv("EVENT_PREFIX", tt.eventPrefix)
				defer os.Unsetenv("EVENT_PREFIX")
			}

			result := workers.GetEventSubjectWithPrefix(tt.event)
			if result != tt.expected {
				t.Errorf("GetEventSubjectWithPrefix() = %v, want %v", result, tt.expected)
			}
		})
	}
}
func TestGetEventScriptionGroup(t *testing.T) {
	tests := []struct {
		name        string
		group       string
		eventPrefix string
		expected    string
	}{
		{
			name:        "with default prefix when env not set",
			group:       "test_group",
			eventPrefix: "",
			expected:    "default_test_group",
		},
		{
			name:        "with custom prefix from env",
			group:       "test_group",
			eventPrefix: "prod",
			expected:    "prod_test_group",
		},
		{
			name:        "with empty group",
			group:       "",
			eventPrefix: "prod",
			expected:    "prod_",
		},
		{
			name:        "with special characters in group",
			group:       "test-group.123",
			eventPrefix: "dev",
			expected:    "dev_test-group.123",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.eventPrefix != "" {
				os.Setenv("EVENT_PREFIX", tt.eventPrefix)
				defer os.Unsetenv("EVENT_PREFIX")
			}

			result := workers.GetEventScriptionGroup(tt.group)
			if result != tt.expected {
				t.Errorf("GetEventScriptionGroup() = %v, want %v", result, tt.expected)
			}
		})
	}
}
