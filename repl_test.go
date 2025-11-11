package main
import "testing"

func TestCleanInput(t *testing.T){
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},{
			input:    "strahinja jokic",
			expected: []string{"strahinja", "jokic"},
		},{
			input:    "trailing space  ",
			expected: []string{"trailing", "space"},
		},{
			input:    "			leading  tabs  ",
			expected: []string{"leading", "tabs"},
		},{
			input:    "tab				spaces",
			expected: []string{"tab", "spaces"},
		},{
			input:    "multiple words here",
			expected: []string{"multiple", "words", "here"},
		},
	}
	for _, c := range cases{
		result := cleanInput(c.input)
		
		if len(result) != len(c.expected){
			t.Errorf("Result doesn't match expected length")
		}
		
		for i, word := range result{
			if word != c.expected[i]{
				t.Errorf("%s doesn't match expected %s", word, c.expected[i])
			}
		}
	}
}




