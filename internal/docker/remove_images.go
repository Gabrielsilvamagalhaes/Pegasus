package docker

import (
	"context"
	"regexp"
	"slices"
)

// ImageName is how a list of images showed one of them.
//
//	docker.ImageName{ID: image.ID, Repository: image.Repository, Tag: image.Tag}
type ImageName struct {
	ID         string `json:"id"`
	Repository string `json:"repository"`
	Tag        string `json:"tag"`
}

const (
	// missingName is what Docker prints for a repository or a tag that is not there.
	missingName = "<none>"
	// changedMark is printed in place of the answer of docker rmi when a tag has moved.
	changedMark = "pegasus-image-changed"
	// imagesAtOnce keeps the script under the 128 KB that Linux allows for one argument.
	imagesAtOnce = 50
)

var (
	imageID = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
	// imageReference is wider than the rule of Docker, but starts no option and ends no quote.
	imageReference = regexp.MustCompile(`^[A-Za-z0-9\[][A-Za-z0-9_.:/\[\]-]{0,511}$`)
)

// RemoveImages removes images by the names in a list that the user saw. A tag that is on
// another image by now stays, and so does an image that a container uses: nothing is forced.
// Docker goes on after one that fails, and the failure has the first reason.
//
//	err := docker.RemoveImages(ctx, tunnel, []docker.ImageName{{ID: image.ID, Repository: "redis", Tag: "7"}})
func RemoveImages(ctx context.Context, server Server, images []ImageName) error {
	commands, err := removals(images)
	if err != nil {
		return err
	}
	var first error
	for some := range slices.Chunk(commands, imagesAtOnce) {
		answers, err := ask(ctx, server, some...)
		if err != nil {
			return err
		}
		for _, given := range answers {
			if err := removalFailure(given); first == nil {
				first = err
			}
		}
	}
	return first
}

// removals has one command for each name. Two images without a full name can have the same ID.
func removals(images []ImageName) ([]string, error) {
	if len(images) == 0 {
		return nil, &Failure{Kind: InvalidImage}
	}
	commands := make([]string, 0, len(images))
	for _, image := range images {
		command, err := image.removal()
		if err != nil {
			return nil, err
		}
		if !slices.Contains(commands, command) {
			commands = append(commands, command)
		}
	}
	return commands, nil
}

// reference is what Docker finds the image by: its ID when it has no full name.
func (i ImageName) reference() string {
	if i.Repository == missingName || i.Tag == missingName {
		return i.ID
	}
	return i.Repository + ":" + i.Tag
}

// removal checks right before docker rmi that the name still leads to the same image. What
// inspect says when there is none is the answer then.
func (i ImageName) removal() (string, error) {
	reference := i.reference()
	if !imageID.MatchString(i.ID) || !imageReference.MatchString(reference) {
		return "", &Failure{Kind: InvalidImage, Message: reference}
	}
	name := quote(reference)
	return "found=$(docker image inspect --format " + quote("{{.Id}}") + " " + name + ") && " +
		`if [ "$found" = ` + i.ID + " ]; then docker rmi " + name + "; else echo " + changedMark + "; false; fi", nil
}

func removalFailure(given answer) error {
	if given.exit != 0 && lastLine(given.output) == changedMark {
		return &Failure{Kind: ImageChanged}
	}
	return failureOf(given)
}
