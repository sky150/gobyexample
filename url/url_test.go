package url

import "testing"  

var parseTests = []struct {
    name string  
    uri  string  
    want *URL  
}{
    {  
        name: "full",   
        uri:  "https://github.com/inancgumus",  
        want: &URL{ 
            Scheme: "https",  
            Host:   "github.com",  
            Path:   "inancgumus",
        },
    },
    {
        name: "without_path",
        uri:  "https://github.com",
        want: &URL{
            Scheme: "https",
            Host:   "github.com",
            Path:   "",
        },
    },
		{ //test covarge
			name: "without_scheme",
			uri: "github.com",
		},
}

func TestParse(t *testing.T) {
    const uri = "https://github.com/inancgumus"

    got, err := Parse(uri)  
    if err != nil {
        t.Fatalf(  
            "Parse(%q) err = %q, want <nil>",
            uri, err,
        )
    }
    want := &URL{	  
        Scheme: "https", Host: "github.com", Path: "inancgumus",
    }
    if *got != *want {  
        t.Errorf(  
            "Parse(%q)\ngot  %#v\nwant %#v",  
            uri, got, want,
        )
    }
}

func TestURLString(t *testing.T) {
    u := &URL{
        Scheme: "https",
        Host:   "github.com",
        Path:   "inancgumus",
    }

    got  := u.String()
    want := "https://github.com/inancgumus"
    if got != want {
        t.Errorf("String() = %q, want %q", got, want)
    }
}

func TestParseWithoutPath(t *testing.T) {
    const uri = "https://github.com"

    got, err := Parse(uri)
    if err != nil {
        t.Fatalf("Parse(%q) err = %q, want <nil>", uri, err)
    }

    want := &URL{
        Scheme: "https", Host: "github.com", Path: "",
    }
    if *got != *want {  
        t.Errorf("Parse(%q)\ngot  %#v\nwant %#v", uri, got, want)
    }
}

func TestParseTable(t *testing.T) {
    for _, tt := range parseTests { //iterate through testccases 
        t.Logf("run %s", tt.name) //log output 

				//fetches data from testcase
        got, err := Parse(tt.uri)  
        if err != nil {  
            t.Fatalf(  
                "Parse(%q) err = %v, want <nil>",  
                tt.uri, err,  
            )   
        }    
        if *got != *tt.want {  
            t.Errorf(  
                "Parse(%q)\ngot  %#v\nwant %#v",  
                tt.uri, got, tt.want,  
            ) 
        }
    }
}
func TestParseError(t *testing.T) { //cover.out only 83.3%, so added this:
	tests := []struct {
			name string
			uri  string
	}{
			{name: "without_scheme", uri: "github.com"},

			/* we'll add more tests soon */
	}
	for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
					_, err := Parse(tt.uri)
					if err == nil {  
							t.Errorf("Parse(%q) err=nil; want an error", tt.uri)
					}
		})
	}
}
