package region

import (
	"encoding/json"
	"strings"
)

const instanceMark = "pegasus-instance:"

// localQuestion is written for sh and has no single quote inside, whatever the login shell
// is. cloud-init, which most cloud images have, leaves the file for every user to read,
// with its secrets taken out.
const localQuestion = `sh -c '
cat /sys/class/dmi/id/sys_vendor
echo ` + instanceMark + `
cat /run/cloud-init/instance-data.json
' 2>/dev/null`

// metadataService answers inside the network of a provider, at an address that no router
// passes on.
type metadataService struct {
	cloud   cloudName
	address string
}

// metadataServices are those of the providers whose region cloud-init leaves out, by the
// vendor that the machine names. Any other server is not made to ask: nobody would answer.
var metadataServices = map[string]metadataService{
	"Hetzner":      {hetzner, "http://169.254.169.254/hetzner/v1/metadata/availability-zone"},
	"DigitalOcean": {digitalOcean, "http://169.254.169.254/metadata/v1/region"},
	"Vultr":        {vultr, "http://169.254.169.254/v1/region/regioncode"},
}

// metadataQuestion never goes through the proxy of the server, which is in another network.
func metadataQuestion(address string) string {
	return `sh -c '
no_proxy=169.254.169.254; export no_proxy
curl -fsS -m 3 ` + address + ` || wget -q -T 3 -O - ` + address + `
' 2>/dev/null`
}

// instanceData is the part of instance-data.json that every provider shares.
type instanceData struct {
	V1 struct {
		CloudName        string `json:"cloud_name"`
		Region           string `json:"region"`
		AvailabilityZone string `json:"availability_zone"`
	} `json:"v1"`
}

// toldByCloudInit returns no code when cloud-init did not run or does not know.
func toldByCloudInit(document string) (cloudName, string) {
	var instance instanceData
	if json.Unmarshal([]byte(document), &instance) != nil {
		return "", ""
	}
	name := cloudName(strings.ToLower(instance.V1.CloudName))
	for _, code := range []string{instance.V1.Region, instance.V1.AvailabilityZone} {
		// "nova" is what OpenStack calls a zone without a name, "default" what cloud-init does.
		if codeShape.MatchString(code) && code != "nova" && code != "default" {
			return name, code
		}
	}
	return "", ""
}
