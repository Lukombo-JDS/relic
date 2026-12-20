package license

import (
	"errors"
	"testing"
)


func TestGetSupportedLicense(t *testing.T) {

    // arrange
    id := "Unlicense"

    // act
    got,err := GetLicense(id)

    // assert
    if err != nil {
        t.Fatalf("unexpected error %v", err)
    }

    if len(got) == 0{
        t.Errorf("expected non-empty license content")
    }
    
}

func TestGetUnsupportedLicense(t *testing.T) {
    // Arrange
    cases := []string{
        "Unknown",
        "",
        "invalid-license",
    }

    for _,id := range cases{

        t.Run(id, func(t *testing.T) {
                // Act
                got, err := GetLicense(id)
            
                // Assert
            
                if !errors.Is(err,ErrUnsupportedLicense) {
                    t.Errorf("expected unsupported license error")
                }
            
                if got != nil {
                    t.Error("expected nil license content")
                }
        })

        
    }


}