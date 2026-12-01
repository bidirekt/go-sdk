package bidirekt_test

import (
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/bidirekt/go-sdk"
)

type PetStatus string

const (
	PetStatusAvailable PetStatus = "available"
	PetStatusAdopted   PetStatus = "adopted"
)

type Adopter interface{ adopter() }

type Owner struct {
	Name string `json:"name" bidirekt:"field"`
}

type Shelter struct {
	City string `json:"city" bidirekt:"field"`
}

func (Owner) adopter()   {}
func (Shelter) adopter() {}

type Pet struct {
	ID          int64     `json:"id" bidirekt:"field"`
	Status      PetStatus `json:"status" bidirekt:"field"`
	AdoptedFrom Adopter   `json:"adoptedFrom" bidirekt:"field union={person: Owner, shelter: Shelter}"`
}

type NewPet struct {
	Name string `json:"name" bidirekt:"field"`
}

type Rating struct {
	Stars int `json:"stars" bidirekt:"field"`
}

var _ = bidirekt.RestProvides("GET", "/pets/*",
	bidirekt.Response(http.StatusOK, Pet{}),
	bidirekt.Response(http.StatusNotFound, nil),
)

var _ = bidirekt.RestProvides(http.MethodPost, "/pets",
	bidirekt.Request(NewPet{}),
	bidirekt.Response(http.StatusCreated, Pet{}),
	bidirekt.Response(http.StatusBadRequest, nil),
)

var _ = bidirekt.RestProvides("GET", "/pets",
	bidirekt.Response(http.StatusOK, []Pet{}),
)

var _ = bidirekt.RestProvides("GET", "/pets/adopted",
	bidirekt.Response(http.StatusOK, []Pet{}, bidirekt.Named("AdoptedPets")),
)

var _ = bidirekt.RestConsumes("petstore_reviews", "GET", "/ratings/*",
	bidirekt.Response(http.StatusOK, Rating{}),
	bidirekt.Response(http.StatusNotFound, nil),
)

var _ = bidirekt.Enum(PetStatusAvailable, PetStatusAdopted)

var _ = bidirekt.Enum[PetStatus]("available", "adopted")

var _ = bidirekt.Schema(Pet{}, bidirekt.Named("PetResponse"))

var _ = bidirekt.Schema(PetStatus(""), bidirekt.Named("Status"), bidirekt.GraphqlType("PetStatus"))

var _ = bidirekt.Schema(NewPet{}, bidirekt.GraphqlType("NewPetInput"))

type PetArgs struct {
	ID int64 `json:"id" bidirekt:"field"`
}

var _ = bidirekt.GraphqlConsumes("petstore_graph", bidirekt.Query("pet"),
	bidirekt.Arguments(PetArgs{}),
	bidirekt.Returns((*Pet)(nil), bidirekt.Named("MaybePet")),
)

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Mutation("adoptPet"),
	bidirekt.Returns(false),
)

var _ = bidirekt.Graph("petstore_graph")

type BornAt string

var _ = bidirekt.Scalar[BornAt]("DateTime")

var _ = bidirekt.Union[Adopter](Owner{}, Shelter{})

func TestDeclarationsCompileAsPackageVariables(t *testing.T) {
	resource := bidirekt.RestProvides("DELETE", "/pets/*", bidirekt.Response(http.StatusNoContent, nil))
	schema := bidirekt.Schema(Owner{}, bidirekt.Named("PetOwner"))
	enum := bidirekt.Enum(PetStatusAvailable)

	equal(t, "RestProvides does nothing at runtime", resource, bidirekt.Resource{})
	equal(t, "Schema does nothing at runtime", schema, bidirekt.SchemaDeclaration{})
	equal(t, "Enum does nothing at runtime", enum, bidirekt.EnumDeclaration{})
}

func TestGraphqlDeclarationsCompileAsPackageVariables(t *testing.T) {
	consumed := bidirekt.GraphqlConsumes("petstore_graph", bidirekt.Query("pets"), bidirekt.Returns([]Pet{}))
	graph := bidirekt.Graph("petstore_graph")
	scalar := bidirekt.Scalar[BornAt]("DateTime")
	union := bidirekt.Union[Adopter](Owner{}, Shelter{})
	typed := bidirekt.Schema(Rating{}, bidirekt.GraphqlType("Rating"))

	equal(t, "GraphqlConsumes does nothing at runtime", consumed, bidirekt.Resource{})
	equal(t, "Graph does nothing at runtime", graph, bidirekt.GraphDeclaration{})
	equal(t, "Scalar does nothing at runtime", scalar, bidirekt.ScalarDeclaration{})
	equal(t, "Union does nothing at runtime", union, bidirekt.UnionDeclaration{})
	equal(t, "Schema with GraphqlType does nothing at runtime", typed, bidirekt.SchemaDeclaration{})
}

func TestDeprecatedNamesReturnTheSameResource(t *testing.T) {
	provided := bidirekt.Provides("GET", "/pets", bidirekt.Response(http.StatusOK, Pet{}))                             //nolint:staticcheck // proves the deprecated wrapper
	consumed := bidirekt.Consumes("petstore_reviews", "GET", "/ratings/*", bidirekt.Response(http.StatusOK, Rating{})) //nolint:staticcheck // proves the deprecated wrapper

	equal(t, "Provides returns what RestProvides returns", provided, bidirekt.RestProvides("GET", "/pets", bidirekt.Response(http.StatusOK, Pet{})))
	equal(t, "Consumes returns what RestConsumes returns", consumed, bidirekt.RestConsumes("petstore_reviews", "GET", "/ratings/*", bidirekt.Response(http.StatusOK, Rating{})))
}

func TestPackageImportsNothing(t *testing.T) {
	output, err := exec.Command("go", "list", "-deps", "github.com/bidirekt/go-sdk").Output()
	if err != nil {
		t.Fatalf("go list: got error %v, want none", err)
	}

	equal(t, "dependencies of the bidirekt package", strings.Fields(string(output)), []string{"github.com/bidirekt/go-sdk"})
}

const sharedStatus = `package shared

import "github.com/bidirekt/go-sdk"

type Status string

const (
	StatusOpen   Status = "open"
	StatusClosed Status = "closed"
)

var _ = bidirekt.Enum(StatusOpen, StatusClosed)
`

func goIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	command := exec.Command("go", args...)
	command.Dir = dir
	command.Env = append(os.Environ(), "GOWORK=off")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("go %v: got error %v, want none\n%s", args, err, output)
	}
	return string(output)
}

func TestAModuleThatOnlyImportsThePackageKeepsItsGoLineAndRequiresNothingElse(t *testing.T) {
	checkout, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("got error %v, want none", err)
	}
	dir := t.TempDir()
	for name, content := range map[string]string{
		"go.mod":    "module example.com/shared\n\ngo 1.22\n\nreplace github.com/bidirekt/go-sdk => " + checkout + "\n",
		"status.go": sharedStatus,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatalf("got error %v, want none", err)
		}
	}

	goIn(t, dir, "mod", "tidy")

	equal(t, "go line", strings.TrimSpace(goIn(t, dir, "list", "-m", "-f", "{{.GoVersion}}")), "1.22")
	equal(t, "modules of the module graph", strings.Fields(goIn(t, dir, "list", "-m", "-f", "{{if not .Main}}{{.Path}}{{end}}", "all")), []string{"github.com/bidirekt/go-sdk"})
}

func equal(t *testing.T, label string, got, want any) {
	t.Helper()
	if reflect.DeepEqual(got, want) {
		return
	}
	if gotText, isText := got.(string); isText {
		t.Errorf("%s:\ngot:\n%s\nwant:\n%s", label, gotText, want)
		return
	}
	t.Errorf("%s:\ngot:  %#v\nwant: %#v", label, got, want)
}
