package docker

import (
	"context"
	"slices"
	"strings"
)

// Image is one image of the server.
//
//	show(image.Repository, image.Tag, image.Size, image.UsedBy)
type Image struct {
	ID         string `json:"id"`
	Repository string `json:"repository"`
	Tag        string `json:"tag"`
	// Size is as Docker says it, such as "212MB".
	Size string `json:"size"`
	// UsedBy counts the containers made from it, stopped ones included.
	UsedBy int `json:"usedBy"`
}

// Images are the images of the server.
//
//	show(len(images.Images), images.Size)
type Images struct {
	Images []Image `json:"images"`
	// Size is what all of them take on the disk, empty when Docker took too long to say.
	Size string `json:"size"`
}

// diskUsage gets few seconds: Docker measures every volume for it.
const diskUsage = "timeout 4 docker system df --format "

// imagesInUse prints the ID of the image of each container. A container can go between
// the two commands, and then the others are still printed.
const imagesInUse = `ids=$(docker ps --all --quiet) && test -n "$ids" && docker inspect --type container ` +
	`--format "{{.Image}}" $ids; true`

// ReadImages reads the images and which of them containers use.
//
//	images, err := docker.ReadImages(ctx, tunnel)
func ReadImages(ctx context.Context, server Server) (Images, error) {
	answers, err := ask(ctx, server,
		"docker images --no-trunc --format "+rowFormat(".ID", ".Repository", ".Tag", ".Size"),
		imagesInUse, diskUsage+rowFormat(".Type", ".Size"))
	if err != nil {
		return Images{}, err
	}
	rows, err := rowsOf(answers[0], 4)
	if err != nil {
		return Images{}, err
	}
	used := map[string]int{}
	for id := range strings.FieldsSeq(answers[1].output) {
		used[id]++
	}
	images := make([]Image, 0, len(rows))
	for _, row := range rows {
		images = append(images, Image{ID: row[0], Repository: row[1], Tag: row[2], Size: row[3], UsedBy: used[row[0]]})
	}
	return Images{Images: images, Size: sizeOfImages(answers[2])}, nil
}

func sizeOfImages(usage answer) string {
	rows, err := rowsOf(usage, 2)
	if err != nil {
		return ""
	}
	for _, row := range rows {
		if row[0] == "Images" {
			return row[1]
		}
	}
	return ""
}

// Volume is one volume of the server.
//
//	show(volume.Name, volume.Folder, volume.UsedBy)
type Volume struct {
	Name   string `json:"name"`
	Driver string `json:"driver"`
	// Folder is where it is on the server.
	Folder string `json:"folder"`
	// UsedBy has the names of the containers with it, stopped ones included.
	UsedBy []string `json:"usedBy"`
}

// ReadVolumes reads the volumes and the containers that have them.
//
//	volumes, err := docker.ReadVolumes(ctx, tunnel)
func ReadVolumes(ctx context.Context, server Server) ([]Volume, error) {
	list := "docker volume ls --format " + rowFormat(".Name", ".Driver", ".Mountpoint")
	rows, containers, err := readWithContainers(ctx, server, list, 3)
	if err != nil {
		return nil, err
	}
	volumes := make([]Volume, 0, len(rows))
	for _, row := range rows {
		volume := Volume{Name: row[0], Driver: row[1], Folder: row[2], UsedBy: []string{}}
		for _, container := range containers {
			if slices.Contains(container.Volumes, volume.Name) {
				volume.UsedBy = append(volume.UsedBy, container.Name)
			}
		}
		volumes = append(volumes, volume)
	}
	return volumes, nil
}

// Network is one network of the server.
//
//	show(network.Name, network.Subnets, network.UsedBy)
type Network struct {
	Name    string   `json:"name"`
	Driver  string   `json:"driver"`
	Subnets []string `json:"subnets"`
	// IsBuiltIn tells one that Docker made for itself.
	IsBuiltIn bool `json:"isBuiltIn"`
	// UsedBy counts the containers in it, stopped ones included.
	UsedBy int `json:"usedBy"`
}

// builtInNetworks are made by Docker. The last two come with a swarm.
var builtInNetworks = []string{"bridge", "host", "none", "ingress", "docker_gwbridge"}

const (
	networkFormat = `["{{.Name}}","{{.Driver}}","{{range .IPAM.Config}}{{.Subnet}},{{end}}"]`
	networksOnly  = `ids=$(docker network ls --quiet) && docker network inspect --format `
)

// ReadNetworks reads the networks and how many containers are in them.
//
//	networks, err := docker.ReadNetworks(ctx, tunnel)
func ReadNetworks(ctx context.Context, server Server) ([]Network, error) {
	rows, containers, err := readWithContainers(ctx, server, networksOnly+quote(networkFormat)+" $ids", 3)
	if err != nil {
		return nil, err
	}
	networks := make([]Network, 0, len(rows))
	for _, row := range rows {
		network := Network{
			Name: row[0], Driver: row[1], Subnets: splitNames(row[2]), IsBuiltIn: slices.Contains(builtInNetworks, row[0]),
		}
		for _, container := range containers {
			if slices.Contains(container.Networks, network.Name) {
				network.UsedBy++
			}
		}
		networks = append(networks, network)
	}
	slices.SortStableFunc(networks, byOrigin)
	return networks, nil
}

// byOrigin puts the networks of the user first.
func byOrigin(a, b Network) int {
	if a.IsBuiltIn == b.IsBuiltIn {
		return strings.Compare(a.Name, b.Name)
	}
	if a.IsBuiltIn {
		return 1
	}
	return -1
}

func readWithContainers(ctx context.Context, server Server, list string, width int) ([][]string, []Container, error) {
	answers, err := ask(ctx, server, list, listContainers())
	if err != nil {
		return nil, nil, err
	}
	rows, err := rowsOf(answers[0], width)
	if err != nil {
		return nil, nil, err
	}
	containers, err := readContainers(answers[1])
	return rows, containers, err
}
