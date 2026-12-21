package main

import (
	_ "net/http/pprof" //nolint // for profiler
	"os"

	"github.com/sirupsen/logrus"
	"github.com/urfave/cli"

	"github.com/harvester/harvester-csi-driver/pkg/config"
	"github.com/harvester/harvester-csi-driver/pkg/csi"
	"github.com/harvester/harvester-csi-driver/pkg/version"
)

var (
	cfg config.Config
)

func main() {
	flags := []cli.Flag{
		cli.StringFlag{
			Name:        "endpoint",
			Value:       "unix:///csi/csi.sock",
			Usage:       "CSI endpoint",
			Destination: &cfg.Endpoint,
		},
		cli.StringFlag{
			Name:        "nodeid",
			Usage:       "Node ID",
			Destination: &cfg.NodeID,
		},
		cli.StringFlag{
			Name:        "kubeconfig",
			Value:       "",
			Usage:       "kubeconfig to access host Harvester cluster",
			Destination: &cfg.KubeConfig,
		},
		cli.BoolFlag{
			Name:        "debug",
			EnvVar:      "DEBUG",
			Usage:       "enable debug loggging",
			Destination: &cfg.Debug,
		},
		cli.StringFlag{
			Name:        "host-storage-class",
			Value:       "",
			EnvVar:      "HOST_STORAGE_CLASS",
			Usage:       "storage class of volumes created in the host cluster",
			Destination: &cfg.HostStorageClass,
		},
		cli.Float64Flag{
			Name:        "kube-api-qps",
			Value:       5,
			EnvVar:      "KUBE_API_QPS",
			Usage:       "QPS to use while communicating with the host Harvester cluster",
			Destination: &cfg.KubeAPIQPS,
		},
		cli.IntFlag{
			Name:        "kube-api-burst",
			Value:       10,
			EnvVar:      "KUBE_API_BURST",
			Usage:       "burst to use while communicating with the host Harvester cluster",
			Destination: &cfg.KubeAPIBurst,
		},
	}

	app := cli.NewApp()

	app.Name = "harvester CSI driver"
	app.Version = version.FriendlyVersion()
	app.Flags = flags
	app.Action = func(c *cli.Context) {
		adjustLogs(&cfg)
		if err := runCSI(c); err != nil {
			logrus.Fatalf("Error running CSI driver: %v", err)
		}
	}

	if err := app.Run(os.Args); err != nil {
		logrus.Fatalf("Error running CSI driver: %v", err)
	}
}

func runCSI(*cli.Context) error {
	manager := csi.GetCSIManager()
	return manager.Run(&cfg)
}

func adjustLogs(cfg *config.Config) {
	logrus.SetOutput(os.Stdout)
	if cfg.Debug {
		logrus.SetLevel(logrus.DebugLevel)
		logrus.Debugf("Loglevel set to %v", logrus.DebugLevel)
	}
}
