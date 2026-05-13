package domain

type Config struct {
	Runtime     string  `yaml:"runtime"`
	Environment string  `yaml:"environment"`
	AWSRegion   string  `yaml:"aws_region"`
	DB          DBConf  `yaml:"db"`
	Catalog     SvcConf `yaml:"acme_catalog"`
	Orders      SvcConf `yaml:"acme_orders"`
	Customers   SvcConf `yaml:"acme_customers"`
	Inventory   SvcConf `yaml:"acme_inventory"`

	EventsConsumer        ConsumerConf `yaml:"events_consumer"`
	EventsResultsConsumer ConsumerConf `yaml:"events_results_consumer"`
	EventsProducer        ProducerConf `yaml:"events_producer"`

	Outputs OutputsConf `yaml:"outputs"`
}

type DBConf struct {
	Host           string `yaml:"host"`
	Port           int    `yaml:"port"`
	Name           string `yaml:"name"`
	User           string `yaml:"user"`
	Password       string `yaml:"password"`
	MaxConnections int    `yaml:"max_connections"`
}

type SvcConf struct {
	Host   string `yaml:"host"`
	APIKey string `yaml:"api_key"`
}

type ConsumerConf struct {
	Workers     int     `yaml:"workers"`
	MaxMessages int     `yaml:"max_messages"`
	SQS         SQSConf `yaml:"sqs"`
}

type SQSConf struct {
	Endpoint string `yaml:"endpoint"`
	QueueURL string `yaml:"queue_url"`
}

type ProducerConf struct {
	SNS SNSTopics `yaml:"sns"`
}

type SNSTopics struct {
	Endpoint                  string `yaml:"endpoint"`
	BooksTopic                string `yaml:"books_topic"`
	AuthorsTopic              string `yaml:"authors_topic"`
	CustomersTopic            string `yaml:"customers_topic"`
	OrdersTopic               string `yaml:"orders_topic"`
	InventoryAdjustmentsTopic string `yaml:"inventory_adjustments_topic"`
	OutputsTopic              string `yaml:"outputs_topic"`
}

type OutputsConf struct {
	SlackWebhook  string `yaml:"slack_webhook"`
	StorageBucket string `yaml:"storage_bucket"`
	AWSRegion     string `yaml:"aws_region"`
}

type ContextField string

const (
	CtxFileID         ContextField = "file_id"
	CtxEntryID        ContextField = "entry_id"
	CtxEntryChecksum  ContextField = "entry_checksum"
	CtxFileType       ContextField = "file_type"
	CtxConsumerName   ContextField = "consumer_name"
	CtxStoreID        ContextField = "store_id"
	CtxCorrelationKey ContextField = "correlation_key"
)
