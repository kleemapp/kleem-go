package params

import (
	"crypto/ecdsa"
	"encoding/json"
	"os"

	pkgerrors "github.com/pkg/errors"

	"github.com/kleemapp/kleem-go/internal/crypto"
	"github.com/kleemapp/kleem-go/internal/enr"
	"github.com/kleemapp/kleem-go/internal/multiaddr"
	messagingtypes "github.com/kleemapp/kleem-go/pkg/messaging/types"
)

// Define available fleets.
const (
	FleetUndefined     = ""
	FleetKleemStaging = "kleem.staging"
	FleetKleemProd    = "kleem.prod"
	FleetWakuSandbox   = "waku.sandbox"
	FleetWakuTest      = "waku.test"
)

type FleetInfo struct {
	WakuNodes            []string                   `json:"wakuNodes"`
	DiscV5BootstrapNodes []string                   `json:"discV5BootstrapNodes"`
	ClusterID            uint16                     `json:"clusterID"`
	StoreNodes           []messagingtypes.StoreNode `json:"storeNodes"`
}
type FleetsMap map[string]FleetInfo

// DefaultWakuNodes is a list of "supported" fleets. This list is populated to clients UI settings.
// DefaultWakuNodes is a list of "supported" fleets. All fleets point to Z3RO infrastructure.
var supportedWakuFleets = FleetsMap{
	FleetKleemStaging: {
		ClusterID: 28,
		WakuNodes: []string{
			"enrtree://AMOYXI6JDJZ7VKWXE4IPUK32U3OEPP35VKJNDRJOA4NUFDI2GYM52@tree.kleem.app",
		},
		DiscV5BootstrapNodes: []string{
			"enrtree://AMOYXI6JDJZ7VKWXE4IPUK32U3OEPP35VKJNDRJOA4NUFDI2GYM52@tree.kleem.app",
			"enr:-LG4QGlidCMCWXjvvzAOUB1rTAP39S6oV63-yZXBzaHy6RxwL80X0zX2M0tfYJf1o26TChlfeJt4KuDcWYAMBtvT7lECgmlkgnY0gmlwhLtNUAuKbXVsdGlhZGRyc4oACAS7TVALBnZggnJzhQAcAQAgiXNlY3AyNTZrMaEC5Do-O1ghJut4SkJiGv8Cq6S7j0kWYIqgKLErRA_RGS6DdGNwgnZgg3VkcIIjKIV3YWt1Mg8",
			"enr:-LG4QMBTZbohiLhHU1ePgQy9Otrk4OboYIcmIKlEVRPObAuOT3KYvLiEP8btliliWrY0mt9fw8kAtl98juC3fHL1ymQCgmlkgnY0gmlwhLtNsmqKbXVsdGlhZGRyc4oACAS7TbJqBnZggnJzhQAcAQAgiXNlY3AyNTZrMaED1r5PHgvuKh1lA6ThL7mtmHXsKr_d5dxyOb_JW58zEBiDdGNwgnZgg3VkcIIjKIV3YWt1Mg8",
		},
		StoreNodes: []messagingtypes.StoreNode{
			{
				ID:   "kleem-node-01",
				ENR:  enr.MustDecode("enr:-LG4QGlidCMCWXjvvzAOUB1rTAP39S6oV63-yZXBzaHy6RxwL80X0zX2M0tfYJf1o26TChlfeJt4KuDcWYAMBtvT7lECgmlkgnY0gmlwhLtNUAuKbXVsdGlhZGRyc4oACAS7TVALBnZggnJzhQAcAQAgiXNlY3AyNTZrMaEC5Do-O1ghJut4SkJiGv8Cq6S7j0kWYIqgKLErRA_RGS6DdGNwgnZgg3VkcIIjKIV3YWt1Mg8"),
				Addr: multiaddr.MustDecode("/ip4/187.77.80.11/tcp/30304/p2p/16Uiu2HAmAnaSoBActn52bjwUNXipTDQcfVUqNkkQLeFEutSy6GG5"),
			},
			{
				ID:   "kleem-node-02",
				ENR:  enr.MustDecode("enr:-LG4QMBTZbohiLhHU1ePgQy9Otrk4OboYIcmIKlEVRPObAuOT3KYvLiEP8btliliWrY0mt9fw8kAtl98juC3fHL1ymQCgmlkgnY0gmlwhLtNsmqKbXVsdGlhZGRyc4oACAS7TbJqBnZggnJzhQAcAQAgiXNlY3AyNTZrMaED1r5PHgvuKh1lA6ThL7mtmHXsKr_d5dxyOb_JW58zEBiDdGNwgnZgg3VkcIIjKIV3YWt1Mg8"),
				Addr: multiaddr.MustDecode("/ip4/187.77.178.106/tcp/30304/p2p/16Uiu2HAmT7Fuda5gCAQRBYLo7xy1XkiJdvKaheJB7rnnLtuXged5"),
			},
		},
	},
	FleetKleemProd: {
		ClusterID: 28,
		WakuNodes: []string{
			"enrtree://AMOYXI6JDJZ7VKWXE4IPUK32U3OEPP35VKJNDRJOA4NUFDI2GYM52@tree.kleem.app",
		},
		DiscV5BootstrapNodes: []string{
			"enrtree://AMOYXI6JDJZ7VKWXE4IPUK32U3OEPP35VKJNDRJOA4NUFDI2GYM52@tree.kleem.app",
			"enr:-LG4QGlidCMCWXjvvzAOUB1rTAP39S6oV63-yZXBzaHy6RxwL80X0zX2M0tfYJf1o26TChlfeJt4KuDcWYAMBtvT7lECgmlkgnY0gmlwhLtNUAuKbXVsdGlhZGRyc4oACAS7TVALBnZggnJzhQAcAQAgiXNlY3AyNTZrMaEC5Do-O1ghJut4SkJiGv8Cq6S7j0kWYIqgKLErRA_RGS6DdGNwgnZgg3VkcIIjKIV3YWt1Mg8",
			"enr:-LG4QMBTZbohiLhHU1ePgQy9Otrk4OboYIcmIKlEVRPObAuOT3KYvLiEP8btliliWrY0mt9fw8kAtl98juC3fHL1ymQCgmlkgnY0gmlwhLtNsmqKbXVsdGlhZGRyc4oACAS7TbJqBnZggnJzhQAcAQAgiXNlY3AyNTZrMaED1r5PHgvuKh1lA6ThL7mtmHXsKr_d5dxyOb_JW58zEBiDdGNwgnZgg3VkcIIjKIV3YWt1Mg8",
		},
		StoreNodes: []messagingtypes.StoreNode{
			{
				ID:   "kleem-node-01",
				ENR:  enr.MustDecode("enr:-LG4QGlidCMCWXjvvzAOUB1rTAP39S6oV63-yZXBzaHy6RxwL80X0zX2M0tfYJf1o26TChlfeJt4KuDcWYAMBtvT7lECgmlkgnY0gmlwhLtNUAuKbXVsdGlhZGRyc4oACAS7TVALBnZggnJzhQAcAQAgiXNlY3AyNTZrMaEC5Do-O1ghJut4SkJiGv8Cq6S7j0kWYIqgKLErRA_RGS6DdGNwgnZgg3VkcIIjKIV3YWt1Mg8"),
				Addr: multiaddr.MustDecode("/ip4/187.77.80.11/tcp/30304/p2p/16Uiu2HAmAnaSoBActn52bjwUNXipTDQcfVUqNkkQLeFEutSy6GG5"),
			},
			{
				ID:   "kleem-node-02",
				ENR:  enr.MustDecode("enr:-LG4QMBTZbohiLhHU1ePgQy9Otrk4OboYIcmIKlEVRPObAuOT3KYvLiEP8btliliWrY0mt9fw8kAtl98juC3fHL1ymQCgmlkgnY0gmlwhLtNsmqKbXVsdGlhZGRyc4oACAS7TbJqBnZggnJzhQAcAQAgiXNlY3AyNTZrMaED1r5PHgvuKh1lA6ThL7mtmHXsKr_d5dxyOb_JW58zEBiDdGNwgnZgg3VkcIIjKIV3YWt1Mg8"),
				Addr: multiaddr.MustDecode("/ip4/187.77.178.106/tcp/30304/p2p/16Uiu2HAmT7Fuda5gCAQRBYLo7xy1XkiJdvKaheJB7rnnLtuXged5"),
			},
		},
	},
	FleetWakuSandbox: {
		ClusterID: 28,
		WakuNodes: []string{
			"enrtree://AMOYXI6JDJZ7VKWXE4IPUK32U3OEPP35VKJNDRJOA4NUFDI2GYM52@tree.kleem.app",
		},
		DiscV5BootstrapNodes: []string{
			"enrtree://AMOYXI6JDJZ7VKWXE4IPUK32U3OEPP35VKJNDRJOA4NUFDI2GYM52@tree.kleem.app",
			"enr:-LG4QGlidCMCWXjvvzAOUB1rTAP39S6oV63-yZXBzaHy6RxwL80X0zX2M0tfYJf1o26TChlfeJt4KuDcWYAMBtvT7lECgmlkgnY0gmlwhLtNUAuKbXVsdGlhZGRyc4oACAS7TVALBnZggnJzhQAcAQAgiXNlY3AyNTZrMaEC5Do-O1ghJut4SkJiGv8Cq6S7j0kWYIqgKLErRA_RGS6DdGNwgnZgg3VkcIIjKIV3YWt1Mg8",
			"enr:-LG4QMBTZbohiLhHU1ePgQy9Otrk4OboYIcmIKlEVRPObAuOT3KYvLiEP8btliliWrY0mt9fw8kAtl98juC3fHL1ymQCgmlkgnY0gmlwhLtNsmqKbXVsdGlhZGRyc4oACAS7TbJqBnZggnJzhQAcAQAgiXNlY3AyNTZrMaED1r5PHgvuKh1lA6ThL7mtmHXsKr_d5dxyOb_JW58zEBiDdGNwgnZgg3VkcIIjKIV3YWt1Mg8",
		},
		StoreNodes: []messagingtypes.StoreNode{
			{
				ID:   "kleem-node-01",
				ENR:  enr.MustDecode("enr:-LG4QGlidCMCWXjvvzAOUB1rTAP39S6oV63-yZXBzaHy6RxwL80X0zX2M0tfYJf1o26TChlfeJt4KuDcWYAMBtvT7lECgmlkgnY0gmlwhLtNUAuKbXVsdGlhZGRyc4oACAS7TVALBnZggnJzhQAcAQAgiXNlY3AyNTZrMaEC5Do-O1ghJut4SkJiGv8Cq6S7j0kWYIqgKLErRA_RGS6DdGNwgnZgg3VkcIIjKIV3YWt1Mg8"),
				Addr: multiaddr.MustDecode("/ip4/187.77.80.11/tcp/30304/p2p/16Uiu2HAmAnaSoBActn52bjwUNXipTDQcfVUqNkkQLeFEutSy6GG5"),
			},
			{
				ID:   "kleem-node-02",
				ENR:  enr.MustDecode("enr:-LG4QMBTZbohiLhHU1ePgQy9Otrk4OboYIcmIKlEVRPObAuOT3KYvLiEP8btliliWrY0mt9fw8kAtl98juC3fHL1ymQCgmlkgnY0gmlwhLtNsmqKbXVsdGlhZGRyc4oACAS7TbJqBnZggnJzhQAcAQAgiXNlY3AyNTZrMaED1r5PHgvuKh1lA6ThL7mtmHXsKr_d5dxyOb_JW58zEBiDdGNwgnZgg3VkcIIjKIV3YWt1Mg8"),
				Addr: multiaddr.MustDecode("/ip4/187.77.178.106/tcp/30304/p2p/16Uiu2HAmT7Fuda5gCAQRBYLo7xy1XkiJdvKaheJB7rnnLtuXged5"),
			},
		},
	},
	FleetWakuTest: {
		ClusterID: 28,
		WakuNodes: []string{
			"enrtree://AMOYXI6JDJZ7VKWXE4IPUK32U3OEPP35VKJNDRJOA4NUFDI2GYM52@tree.kleem.app",
		},
		DiscV5BootstrapNodes: []string{
			"enrtree://AMOYXI6JDJZ7VKWXE4IPUK32U3OEPP35VKJNDRJOA4NUFDI2GYM52@tree.kleem.app",
			"enr:-LG4QGlidCMCWXjvvzAOUB1rTAP39S6oV63-yZXBzaHy6RxwL80X0zX2M0tfYJf1o26TChlfeJt4KuDcWYAMBtvT7lECgmlkgnY0gmlwhLtNUAuKbXVsdGlhZGRyc4oACAS7TVALBnZggnJzhQAcAQAgiXNlY3AyNTZrMaEC5Do-O1ghJut4SkJiGv8Cq6S7j0kWYIqgKLErRA_RGS6DdGNwgnZgg3VkcIIjKIV3YWt1Mg8",
			"enr:-LG4QMBTZbohiLhHU1ePgQy9Otrk4OboYIcmIKlEVRPObAuOT3KYvLiEP8btliliWrY0mt9fw8kAtl98juC3fHL1ymQCgmlkgnY0gmlwhLtNsmqKbXVsdGlhZGRyc4oACAS7TbJqBnZggnJzhQAcAQAgiXNlY3AyNTZrMaED1r5PHgvuKh1lA6ThL7mtmHXsKr_d5dxyOb_JW58zEBiDdGNwgnZgg3VkcIIjKIV3YWt1Mg8",
		},
		StoreNodes: []messagingtypes.StoreNode{
			{
				ID:   "kleem-node-01",
				ENR:  enr.MustDecode("enr:-LG4QGlidCMCWXjvvzAOUB1rTAP39S6oV63-yZXBzaHy6RxwL80X0zX2M0tfYJf1o26TChlfeJt4KuDcWYAMBtvT7lECgmlkgnY0gmlwhLtNUAuKbXVsdGlhZGRyc4oACAS7TVALBnZggnJzhQAcAQAgiXNlY3AyNTZrMaEC5Do-O1ghJut4SkJiGv8Cq6S7j0kWYIqgKLErRA_RGS6DdGNwgnZgg3VkcIIjKIV3YWt1Mg8"),
				Addr: multiaddr.MustDecode("/ip4/187.77.80.11/tcp/30304/p2p/16Uiu2HAmAnaSoBActn52bjwUNXipTDQcfVUqNkkQLeFEutSy6GG5"),
			},
			{
				ID:   "kleem-node-02",
				ENR:  enr.MustDecode("enr:-LG4QMBTZbohiLhHU1ePgQy9Otrk4OboYIcmIKlEVRPObAuOT3KYvLiEP8btliliWrY0mt9fw8kAtl98juC3fHL1ymQCgmlkgnY0gmlwhLtNsmqKbXVsdGlhZGRyc4oACAS7TbJqBnZggnJzhQAcAQAgiXNlY3AyNTZrMaED1r5PHgvuKh1lA6ThL7mtmHXsKr_d5dxyOb_JW58zEBiDdGNwgnZgg3VkcIIjKIV3YWt1Mg8"),
				Addr: multiaddr.MustDecode("/ip4/187.77.178.106/tcp/30304/p2p/16Uiu2HAmT7Fuda5gCAQRBYLo7xy1XkiJdvKaheJB7rnnLtuXged5"),
			},
		},
	},
}

var defaultPushNotificationServers = []*ecdsa.PublicKey{
	crypto.MustDecodePubkeyString("04401ba5eda402678dc78a0a40fd0795f4ea8b1e34972c4d15cf33ac01292341c89f0cbc637fa9f7a3ffe0b9dfe90e9cdae7a14925500ab01b6a91c67bae42a97a"),
	crypto.MustDecodePubkeyString("04181141b1d111908aaf05f4788e6778ec07073a1d4e1ce43c73815c40ee4e7345a1cbf5a90a45f601bf3763f12be63b01624ba1f36eeb9572455e7034b8f9f2c4"),
	crypto.MustDecodePubkeyString("045ffc34d5ffda180d94cd3974d9ed2bb082ede68f342babdbe801ceffb7da902087d43f9aa961c7b85029358874c08ef04ecad9f1d95a1f0e448cbdd5d04350c7"),
}

func loadWakuFleetsFromFile(filepath string) (FleetsMap, error) {
	// Read the JSON file to populate the supportedWakuFleets map
	file, err := os.Open(filepath)
	if err != nil {
		err = pkgerrors.Wrap(err, "failed to open fleets json file")
		return nil, err
	}

	defer file.Close()

	var overrideFleets FleetsMap
	decoder := json.NewDecoder(file)

	err = decoder.Decode(&overrideFleets)
	if err != nil {
		err = pkgerrors.Wrap(err, "failed to decode fleets json file")
		return nil, err
	}

	return overrideFleets, nil
}

func LoadWakuFleetsFromFile(filepath string) error {
	fleetsMap, err := loadWakuFleetsFromFile(filepath)
	if err != nil {
		return err
	}

	supportedWakuFleets = fleetsMap
	return nil
}

func loadPushFleetsFromFile(filepath string) ([]string, error) {
	file, err := os.Open(filepath)
	if err != nil {
		err = pkgerrors.Wrap(err, "failed to open push notifications json file")
		return nil, err
	}

	defer file.Close()

	var overridePushNotificationsServers []string
	decoder := json.NewDecoder(file)

	err = decoder.Decode(&overridePushNotificationsServers)
	if err != nil {
		err = pkgerrors.Wrap(err, "failed to decode push notifications json file")
		return nil, err
	}

	return overridePushNotificationsServers, err
}

func LoadPushFleetsFromFile(filepath string) error {
	pushNotifications, err := loadPushFleetsFromFile(filepath)
	if err != nil {
		return err
	}

	defaultPushNotificationServers = make([]*ecdsa.PublicKey, len(pushNotifications))
	for i, pushNotification := range pushNotifications {
		publicKey, err := crypto.DecodePubkeyString(pushNotification)
		if err != nil {
			return err
		}
		defaultPushNotificationServers[i] = publicKey
	}

	return nil
}

func DefaultWakuNodes(fleet string) []string {
	return supportedWakuFleets[fleet].WakuNodes
}

func DefaultDiscV5Nodes(fleet string) []string {
	return supportedWakuFleets[fleet].DiscV5BootstrapNodes
}

func DefaultClusterID(fleet string) uint16 {
	return supportedWakuFleets[fleet].ClusterID
}

func IsFleetSupported(fleet string) bool {
	_, ok := supportedWakuFleets[fleet]
	return ok
}

func GetSupportedFleets() FleetsMap {
	return supportedWakuFleets
}

func DefaultStoreNodes(fleet string) []messagingtypes.StoreNode {
	return supportedWakuFleets[fleet].StoreNodes
}

func DefaultPushNotificationServers() []*ecdsa.PublicKey {
	servers := make([]*ecdsa.PublicKey, len(defaultPushNotificationServers))
	copy(servers, defaultPushNotificationServers)
	return servers
}

func DefaultClusterConfig(fleet string) ClusterConfig {
	return ClusterConfig{
		Enabled:              true,
		Fleet:                fleet,
		WakuNodes:            DefaultWakuNodes(fleet),
		DiscV5BootstrapNodes: DefaultDiscV5Nodes(fleet),
		ClusterID:            DefaultClusterID(fleet),
	}
}
