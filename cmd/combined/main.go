package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"net"
	"net/http"

	astroV1 "github.com/binuud/astro/gen/go/v1/astro"
	"github.com/binuud/astro/pkg/servers/astroServer"
	"github.com/binuud/astro/pkg/servers/citiesServer"
	"github.com/binuud/astro/pkg/servers/ephimerisServer"
	"github.com/binuud/astro/pkg/servers/panchangServer"
	spahttpserver "github.com/binuud/watchdog/pkg/spaHttpServer"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/rs/cors"
	"github.com/sirupsen/logrus"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
)

//go:embed ui/*
var embeddedFiles embed.FS

var (
	server_grpc_port = flag.Int("grpc_port", 9090, "Astro Calculations GRPC Serverport, no token required unsecured")
	server_http_port = flag.Int("http_port", 9080, "Astro Calculations HTTP Server port, no token required unsecured")
)

func serveUI() *http.ServeMux {

	// Strip the "ui" prefix from the embedded paths
	// so we don't have to include "/ui/" in your URLs.
	uiFS, err := fs.Sub(embeddedFiles, "ui")
	if err != nil {
		panic(err)
	}

	// Initialize our SPA handler wrapper
	handler := spahttpserver.SpaFileSystem{
		BaseFS:    uiFS,
		IndexPath: "index.html",
	}

	httpMux := http.NewServeMux()

	httpMux.Handle("/", handler)

	logrus.Infof("Server directory %s -> %s", "/", ".")

	return httpMux
}

// starting the http server from the GPRC generated code
func runHtppServer() {

	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Create a client connection to the gRPC server we just started
	// This is where the gRPC-Gateway proxies the requests
	conn, err := grpc.NewClient(
		fmt.Sprintf("0.0.0.0:%d", *server_grpc_port),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalln("Failed to dial server:", err)
	}

	gwMux := runtime.NewServeMux()

	err = astroV1.RegisterAstroHandler(ctx, gwMux, conn)
	if err != nil {
		log.Fatalln(err)
	}

	err = astroV1.RegisterPanchangHandler(ctx, gwMux, conn)
	if err != nil {
		log.Fatalln(err)
	}

	err = astroV1.RegisterCitiesHandler(ctx, gwMux, conn)
	if err != nil {
		log.Fatalln(err)
	}

	httpMux := serveUI()
	httpMux.Handle("/api/", http.StripPrefix("/api", gwMux))

	// Configure CORS options as needed
	corsEnabledMux := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"}, // Replace "*" with specific origin(s) for production
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type"}, // []string{"Authorization", "Content-Type", "Accept"},
		AllowCredentials: true,
		Debug:            false, // Set to true to trace CORS errors in console
	})

	corsEnabledHandler := corsEnabledMux.Handler(httpMux)

	gwServer := &http.Server{
		Addr:    fmt.Sprintf("0.0.0.0:%d", *server_http_port),
		Handler: corsEnabledHandler,
	}
	logrus.Infof("Server directory %s -> %s", "/", "UI server")
	logrus.Infof("Server directory %s -> %s", "/api/", "panchang server")
	logrus.Infof("Server directory %s -> %s", "/api/", "astro server")
	log.Infof("HTTP server started on port %v", *server_http_port)
	// Start HTTP server (and proxy calls to gRPC server endpoint)
	log.Fatalln(gwServer.ListenAndServe())

}

func runGRPCServer() {

	insecureConn, err := net.Listen("tcp", fmt.Sprintf(":%d", *server_grpc_port))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	insecureServer := grpc.NewServer()

	astroV1.RegisterCitiesServer(insecureServer, citiesServer.NewGrpcCitiesServer())
	astroV1.RegisterEphimerisServer(insecureServer, ephimerisServer.NewGrpcEphimerisServer())

	astroV1.RegisterAstroServer(insecureServer, astroServer.NewGrpcAstroServer())
	astroV1.RegisterPanchangServer(insecureServer, panchangServer.NewGrpcPanchangerver())

	// Register reflection service on gRPC server.
	reflection.Register(insecureServer)

	log.Infof("Astro Calculations GRPC Server *) (* listening on (%v)", insecureConn.Addr())
	log.Fatalln(insecureServer.Serve(insecureConn))

}

func main() {

	flag.Parse()

	log.Info("Astro Calc - Combined Astro, Panchang, Ephimeris !")
	log.Info("--------->>>> Starting Astro Calc Microservice  <<<----------")

	go func() {
		runGRPCServer()
	}()

	runHtppServer()

}
