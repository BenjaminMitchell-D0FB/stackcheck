package audit

import (
	"path"
	"strings"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
)

func isDatabase(c container.InspectResponse, port network.Port) bool {
	if port.Proto() != "tcp" {
		return false
	}
	image := strings.ToLower(path.Base(c.Config.Image))
	image, _, _ = strings.Cut(image, "@")
	image, _, _ = strings.Cut(image, ":")
	switch image {
	case "postgres", "postgresql", "postgis":
		return port.Num() == 5432
	case "mysql", "mariadb", "percona":
		return port.Num() == 3306
	case "redis", "valkey":
		return port.Num() == 6379
	case "mongo", "mongodb":
		return port.Num() == 27017
	case "mssql", "mssql-server":
		return port.Num() == 1433
	}
	return false
}
