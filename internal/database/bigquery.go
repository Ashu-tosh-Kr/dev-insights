package database

import (
    "cloud.google.com/go/bigquery"
    "context"
    "fmt"
    "google.golang.org/api/iterator"
    "log"
    "os"
    "sync"
)

var (
    bqClient     *bigquery.Client
    bqClientOnce sync.Once
)

// NewBigQuery creates a BigQuery client using ADC for the given project ID.
func NewBigQueryClient(ctx context.Context, projectID string) (*bigquery.Client, error) {
    return bigquery.NewClient(ctx, projectID)
}

// CloseBigQuery closes the BigQuery client.
func CloseBigQuery(c *bigquery.Client) error {
    if c == nil {
        return nil
    }
    return c.Close()
}

// CheckBigQueryTable runs a trivial query against a fully-qualified table to verify connectivity.
// Example: projectID=my-proj, dataset=my_ds, table=scm_compute_columns
func CheckBigQueryTable(ctx context.Context, client *bigquery.Client, projectID, dataset, table string) error {
    q := client.Query(fmt.Sprintf("SELECT 1 FROM `%s.%s.%s` LIMIT 1", projectID, dataset, table))
    it, err := q.Read(ctx)
    if err != nil {
        return err
    }
    var vals []bigquery.Value
    if err := it.Next(&vals); err != nil && err != iterator.Done {
        return err
    }
    return nil
}

// InitClientFromEnv reads BQ_* env vars and initializes a client if BQ_PROJECT_ID is set.
// Returns: client, projectID, dataset, table, presentFlag, error.
// presentFlag indicates whether BQ_PROJECT_ID was provided. If false, client will be nil and err nil.
func InitClientFromEnv(ctx context.Context) (*bigquery.Client, string, string, string, bool, error) {
    projectID := os.Getenv("BQ_PROJECT_ID")
    if projectID == "" {
        return nil, "", "", "", false, nil
    }
    dataset := os.Getenv("BQ_DATASET")
    table := os.Getenv("BQ_TABLE")
    if table == "" {
        table = "scm_compute_columns"
    }
    c, err := NewBigQueryClient(ctx, projectID)
    if err != nil {
        return nil, projectID, dataset, table, true, err
    }
    return c, projectID, dataset, table, true, nil
}

// NewBigQuery initializes a singleton BigQuery client like Postgres New().
// It requires BQ_PROJECT_ID and BQ_DATASET env vars.
// It performs a simple SELECT 1 on BQ_TABLE (default scm_compute_columns) and fatals on failure.
func NewBigQuery() *bigquery.Client {
    bqClientOnce.Do(func() {
        projectID := os.Getenv("BQ_PROJECT_ID")
        if projectID == "" {
            log.Fatal("BQ_PROJECT_ID environment variable is required")
        }
        dataset := os.Getenv("BQ_DATASET")
        if dataset == "" {
            log.Fatal("BQ_DATASET environment variable is required")
        }
        table := os.Getenv("BQ_TABLE")
        if table == "" {
            table = "scm_compute_columns"
        }
        var err error
        bqClient, err = bigquery.NewClient(context.Background(), projectID)
        if err != nil {
            log.Fatalf("Failed to create BigQuery client: %v", err)
        }
        if err := CheckBigQueryTable(context.Background(), bqClient, projectID, dataset, table); err != nil {
            log.Fatalf("Failed to query BigQuery table %s.%s.%s: %v", projectID, dataset, table, err)
        }
        log.Printf("Successfully connected to BigQuery %s.%s.%s", projectID, dataset, table)
    })
    return bqClient
}

// CloseBigQueryDefault closes the singleton BigQuery client if initialized.
func CloseBigQueryDefault() {
    if bqClient != nil {
        _ = bqClient.Close()
    }
}
