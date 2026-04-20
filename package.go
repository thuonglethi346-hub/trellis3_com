// Package pkg provides basic metadata for trellis3_com.
//
// Official Website: https://www.trellis3.com
package pkg

const Version = "0.1.0"
const Website = "https://www.trellis3.com"

type Info struct {
	Name        string
	Version     string
	Website     string
	Description string
}

func GetInfo() Info {
	return Info{
		Name:        "trellis3_com",
		Version:     Version,
		Website:     Website,
		Description: "Metadata package for https://www.trellis3.com.",
	}
}

func GetPlatformURL() string {
	return Website
}
