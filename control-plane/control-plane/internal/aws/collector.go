package aws

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/cloudwatch"
	"github.com/aws/aws-sdk-go/service/cloudwatchlogs"
	"github.com/aws/aws-sdk-go/service/ecs"
)

// AWSCollector handles all AWS API interactions for live data collection
type AWSCollector struct {
	session     *session.Session
	ecsClient   *ecs.ECS
	cwClient    *cloudwatch.CloudWatch
	logsClient  *cloudwatchlogs.CloudWatchLogs
	clusterName string
	region      string
	mu          sync.RWMutex
	
	// Multi-region scanning
	regionalClients map[string]*regionalClient
	scanAllRegions  bool
}

// regionalClient contains AWS clients for a specific region
type regionalClient struct {
	ecsClient   *ecs.ECS
	cwClient    *cloudwatch.CloudWatch
	logsClient  *cloudwatchlogs.CloudWatchLogs
	region      string
}

// ECSService represents a SLIM service discovered in ECS
type ECSService struct {
	ServiceName       string                 `json:"service_name"`
	TaskArn           string                 `json:"task_arn"`
	Region            string                 `json:"region"`
	Status            string                 `json:"status"`
	RunningCount      int32                  `json:"running_count"`
	DesiredCount      int32                  `json:"desired_count"`
	CPUUtilization    float64                `json:"cpu_utilization"`
	MemoryUtilization float64                `json:"memory_utilization"`
	PublicIP          string                 `json:"public_ip"`
	PrivateIP         string                 `json:"private_ip"`
	Ports             []int32                `json:"ports"`
	LastHeartbeat     *time.Time             `json:"last_heartbeat"`
	CreatedAt         *time.Time             `json:"created_at"`
	Tags              map[string]string      `json:"tags"`
	Metrics           *ServiceMetrics        `json:"metrics"`
	Tasks             []*ECSTask             `json:"tasks"`
}

// ECSTask represents an individual ECS task
type ECSTask struct {
	TaskArn           string     `json:"task_arn"`
	LastStatus        string     `json:"last_status"`
	DesiredStatus     string     `json:"desired_status"`
	AvailabilityZone  string     `json:"availability_zone"`
	CreatedAt         *time.Time `json:"created_at"`
	StartedAt         *time.Time `json:"started_at"`
	PrivateIP         string     `json:"private_ip"`
	PublicIP          string     `json:"public_ip"`
	NetworkInterfaces []string   `json:"network_interfaces"`
}

// ServiceMetrics contains CloudWatch metrics for a service
type ServiceMetrics struct {
	ServiceName       string    `json:"service_name"`
	CPUUtilization    float64   `json:"cpu_utilization"`
	MemoryUtilization float64   `json:"memory_utilization"`
	NetworkIn         float64   `json:"network_in"`
	NetworkOut        float64   `json:"network_out"`
	RequestCount      int64     `json:"request_count"`
	ErrorRate         float64   `json:"error_rate"`
	LastUpdated       time.Time `json:"last_updated"`
}

// LogEntry represents a CloudWatch log entry
type LogEntry struct {
	Timestamp   time.Time `json:"timestamp"`
	Level       string    `json:"level"`
	ServiceName string    `json:"service_name"`
	Message     string    `json:"message"`
	LogGroup    string    `json:"log_group"`
	LogStream   string    `json:"log_stream"`
	Region      string    `json:"region"`
	TaskArn     string    `json:"task_arn"`
}

// NewAWSCollector creates a new AWS collector for the specified region and cluster
func NewAWSCollector(region, clusterName string) (*AWSCollector, error) {
	sess, err := session.NewSession(&aws.Config{
		Region: aws.String(region),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create AWS session: %v", err)
	}

	collector := &AWSCollector{
		session:         sess,
		ecsClient:       ecs.New(sess),
		cwClient:        cloudwatch.New(sess),
		logsClient:      cloudwatchlogs.New(sess),
		clusterName:     clusterName,
		region:          region,
		regionalClients: make(map[string]*regionalClient),
		scanAllRegions:  true, // Enable global scanning
	}

	// Test AWS connection
	if err := collector.testConnection(); err != nil {
		return nil, fmt.Errorf("AWS connection test failed: %v", err)
	}

	log.Printf("✅ AWS Collector initialized for region %s, cluster %s", region, clusterName)
	return collector, nil
}

// testConnection verifies AWS credentials and cluster access
func (a *AWSCollector) testConnection() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Test ECS access
	_, err := a.ecsClient.DescribeClustersWithContext(ctx, &ecs.DescribeClustersInput{
		Clusters: []*string{aws.String(a.clusterName)},
	})
	if err != nil {
		return fmt.Errorf("ECS access test failed: %v", err)
	}

	// Test CloudWatch access
	_, err = a.cwClient.ListMetricsWithContext(ctx, &cloudwatch.ListMetricsInput{
		Namespace: aws.String("AWS/ECS"),
	})
	if err != nil {
		return fmt.Errorf("CloudWatch access test failed: %v", err)
	}

	return nil
}

// DiscoverSLIMServices finds all SLIM-related services globally across all regions
func (a *AWSCollector) DiscoverSLIMServices() ([]*ECSService, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	var allServices []*ECSService

	if a.scanAllRegions {
		// Multi-region discovery
		log.Printf("🌍 Starting GLOBAL AWS service discovery...")
		
		// Initialize regional clients if not done
		if err := a.initializeRegionalClients(); err != nil {
			log.Printf("⚠️  Failed to initialize regional clients: %v", err)
			log.Printf("🔄 Falling back to single-region discovery in %s", a.region)
			// Fall back to primary region only
			return a.discoverInRegion(a.region, a.clusterName)
		}

		// Log which regions we're scanning
		var regionNames []string
		for regionName := range a.regionalClients {
			regionNames = append(regionNames, regionName)
		}
		log.Printf("🔍 Scanning %d regions: %v", len(regionNames), regionNames)

		// Scan all regions in parallel
		var wg sync.WaitGroup
		var mu sync.Mutex
		scannedRegions := 0
		activeRegions := []string{}
		
		for regionName, client := range a.regionalClients {
			wg.Add(1)
			go func(region string, client *regionalClient) {
				defer wg.Done()
				
				// Discover services in this region
				services, err := a.discoverInRegionWithClient(region, client)
				if err != nil {
					log.Printf("❌ Failed to discover services in region %s: %v", region, err)
					return
				}
				
				mu.Lock()
				scannedRegions++
				if len(services) > 0 {
					log.Printf("✅ Found %d SLIM services in region %s", len(services), region)
					allServices = append(allServices, services...)
					activeRegions = append(activeRegions, region)
				} else {
					log.Printf("[INFO] 🔍 %s: discovered 0 services", region)
				}
				mu.Unlock()
			}(regionName, client)
		}
		
		wg.Wait()
		
		log.Printf("✅ Global discovery complete: %d services found across %d regions (scanned %d globally)",
			len(allServices), len(activeRegions), scannedRegions)
		log.Printf("   Active regions: %v", activeRegions)
		
	} else {
		// Single region discovery (legacy mode)
		log.Printf("🔄 Single-region discovery mode (region: %s)", a.region)
		return a.discoverInRegion(a.region, a.clusterName)
	}

	return allServices, nil
}

// discoverInRegion discovers services in a specific region (legacy single-region method)
func (a *AWSCollector) discoverInRegion(region, clusterName string) ([]*ECSService, error) {
	listInput := &ecs.ListServicesInput{
		Cluster: aws.String(clusterName),
	}

	listResult, err := a.ecsClient.ListServices(listInput)
	if err != nil {
		return nil, fmt.Errorf("failed to list ECS services in %s: %v", region, err)
	}

	if len(listResult.ServiceArns) == 0 {
		return []*ECSService{}, nil
	}

	describeInput := &ecs.DescribeServicesInput{
		Cluster:  aws.String(clusterName),
		Services: listResult.ServiceArns,
	}

	describeResult, err := a.ecsClient.DescribeServices(describeInput)
	if err != nil {
		return nil, fmt.Errorf("failed to describe ECS services in %s: %v", region, err)
	}

	var services []*ECSService
	for _, service := range describeResult.Services {
		if a.isSLIMService(service) {
			ecsService, err := a.convertToECSService(service)
			if err != nil {
				log.Printf("Failed to convert service %s: %v", *service.ServiceName, err)
				continue
			}
			
			// Set region for this service
			ecsService.Region = region
			services = append(services, ecsService)
		}
	}

	return services, nil
}

// discoverInRegionWithClient discovers services using a specific regional client
func (a *AWSCollector) discoverInRegionWithClient(region string, client *regionalClient) ([]*ECSService, error) {
	// List all clusters in this region
	clusterListResult, err := client.ecsClient.ListClusters(&ecs.ListClustersInput{})
	if err != nil {
		return nil, fmt.Errorf("failed to list clusters in %s: %v", region, err)
	}

	var allServices []*ECSService

	// Scan all clusters in the region
	for _, clusterArn := range clusterListResult.ClusterArns {
		clusterName := extractClusterName(*clusterArn)
		
		listInput := &ecs.ListServicesInput{
			Cluster: clusterArn,
		}

		listResult, err := client.ecsClient.ListServices(listInput)
		if err != nil {
			log.Printf("Failed to list services in cluster %s/%s: %v", region, clusterName, err)
			continue
		}

		if len(listResult.ServiceArns) == 0 {
			continue
		}

		describeInput := &ecs.DescribeServicesInput{
			Cluster:  clusterArn,
			Services: listResult.ServiceArns,
		}

		describeResult, err := client.ecsClient.DescribeServices(describeInput)
		if err != nil {
			log.Printf("Failed to describe services in cluster %s/%s: %v", region, clusterName, err)
			continue
		}

		for _, service := range describeResult.Services {
			if a.isSLIMService(service) {
				ecsService, err := a.convertToECSServiceWithRegion(service, region)
				if err != nil {
					log.Printf("Failed to convert service %s: %v", *service.ServiceName, err)
					continue
				}
				allServices = append(allServices, ecsService)
			}
		}
	}

	return allServices, nil
}

// initializeRegionalClients sets up AWS clients for all major regions
func (a *AWSCollector) initializeRegionalClients() error {
	// Major AWS regions for SLIM deployment
	regions := []string{
		"us-east-1", "us-east-2", "us-west-1", "us-west-2",
		"eu-west-1", "eu-west-2", "eu-west-3", "eu-central-1",
		"ap-southeast-1", "ap-southeast-2", "ap-northeast-1", "ap-northeast-2",
		"ap-south-1", "ca-central-1", "sa-east-1",
	}

	successCount := 0
	failureCount := 0

	log.Printf("🔧 Initializing regional AWS clients for %d regions...", len(regions))

	for _, region := range regions {
		if _, exists := a.regionalClients[region]; exists {
			successCount++
			continue // Already initialized
		}

		// Create session for this region with timeout
		sess, err := session.NewSession(&aws.Config{
			Region: aws.String(region),
		})
		if err != nil {
			log.Printf("❌ Failed to create session for region %s: %v", region, err)
			failureCount++
			continue
		}

		// Create regional client
		client := &regionalClient{
			ecsClient:  ecs.New(sess),
			cwClient:   cloudwatch.New(sess),
			logsClient: cloudwatchlogs.New(sess),
			region:     region,
		}

		// Validate the client by testing basic ECS access
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_, err = client.ecsClient.ListClustersWithContext(ctx, &ecs.ListClustersInput{})
		cancel()

		if err != nil {
			log.Printf("❌ Failed to validate ECS access for region %s: %v", region, err)
			failureCount++
			continue
		}

		// Client is working, add it to the map
		a.regionalClients[region] = client
		successCount++
		log.Printf("✅ Successfully initialized region %s", region)
	}

	log.Printf("🎯 Regional client initialization complete: %d success, %d failures", successCount, failureCount)

	// Require at least 3 working regions for global discovery
	if successCount < 3 {
		return fmt.Errorf("insufficient working regions: %d success, %d failures (minimum 3 required)", successCount, failureCount)
	}

	log.Printf("✅ Initialized AWS clients for %d regions (ready for global discovery)", successCount)
	return nil
}

// extractClusterName extracts cluster name from cluster ARN
func extractClusterName(clusterArn string) string {
	parts := strings.Split(clusterArn, "/")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return clusterArn
}

// convertToECSServiceWithRegion converts AWS ECS service with specified region
func (a *AWSCollector) convertToECSServiceWithRegion(service *ecs.Service, region string) (*ECSService, error) {
	ecsService := &ECSService{
		ServiceName:  aws.StringValue(service.ServiceName),
		Region:       region, // Explicitly set region
		Status:       aws.StringValue(service.Status),
		RunningCount: int32(aws.Int64Value(service.RunningCount)),
		DesiredCount: int32(aws.Int64Value(service.DesiredCount)),
		CreatedAt:    service.CreatedAt,
		Tags:         make(map[string]string),
	}

	// Extract tags
	if service.Tags != nil {
		for _, tag := range service.Tags {
			ecsService.Tags[aws.StringValue(tag.Key)] = aws.StringValue(tag.Value)
		}
	}

	return ecsService, nil
}

// isSLIMService determines if an ECS service is SLIM-related
func (a *AWSCollector) isSLIMService(service *ecs.Service) bool {
	serviceName := aws.StringValue(service.ServiceName)

	// Check by service name patterns
	slimPatterns := []string{
		"slim-",
		"question-agent",
		"answer-agent",
		"control-plane",
		"ai-agent",
		"trading-agent",
		"data-agent",
	}

	for _, pattern := range slimPatterns {
		if strings.Contains(strings.ToLower(serviceName), pattern) {
			return true
		}
	}

	// Check service tags
	if service.Tags != nil {
		for _, tag := range service.Tags {
			if aws.StringValue(tag.Key) == "slim-component" {
				return true
			}
			if aws.StringValue(tag.Key) == "auto-monitor" && aws.StringValue(tag.Value) == "true" {
				return true
			}
		}
	}

	return false
}

// convertToECSService converts AWS ECS service to our internal structure
func (a *AWSCollector) convertToECSService(service *ecs.Service) (*ECSService, error) {
	ecsService := &ECSService{
		ServiceName:  aws.StringValue(service.ServiceName),
		Region:       a.region,
		Status:       aws.StringValue(service.Status),
		RunningCount: int32(aws.Int64Value(service.RunningCount)),
		DesiredCount: int32(aws.Int64Value(service.DesiredCount)),
		CreatedAt:    service.CreatedAt,
		Tags:         make(map[string]string),
	}

	// Extract tags
	if service.Tags != nil {
		for _, tag := range service.Tags {
			ecsService.Tags[aws.StringValue(tag.Key)] = aws.StringValue(tag.Value)
		}
	}

	return ecsService, nil
}

// getTasksForService retrieves all tasks for a specific service
func (a *AWSCollector) getTasksForService(serviceName string) ([]*ECSTask, error) {
	// List tasks for the service
	taskList, err := a.ecsClient.ListTasks(&ecs.ListTasksInput{
		Cluster:     aws.String(a.clusterName),
		ServiceName: aws.String(serviceName),
	})
	if err != nil {
		return nil, err
	}

	if len(taskList.TaskArns) == 0 {
		return []*ECSTask{}, nil
	}

	// Get detailed task information
	taskDetails, err := a.ecsClient.DescribeTasks(&ecs.DescribeTasksInput{
		Cluster: aws.String(a.clusterName),
		Tasks:   taskList.TaskArns,
	})
	if err != nil {
		return nil, err
	}

	var tasks []*ECSTask

	for _, task := range taskDetails.Tasks {
		ecsTask := &ECSTask{
			TaskArn:          aws.StringValue(task.TaskArn),
			LastStatus:       aws.StringValue(task.LastStatus),
			DesiredStatus:    aws.StringValue(task.DesiredStatus),
			AvailabilityZone: aws.StringValue(task.AvailabilityZone),
			CreatedAt:        task.CreatedAt,
			StartedAt:        task.StartedAt,
		}

		// Extract network information
		if task.Attachments != nil {
			for _, attachment := range task.Attachments {
				if aws.StringValue(attachment.Type) == "ElasticNetworkInterface" {
					for _, detail := range attachment.Details {
						switch aws.StringValue(detail.Name) {
						case "privateIPv4Address":
							ecsTask.PrivateIP = aws.StringValue(detail.Value)
						case "networkInterfaceId":
							ecsTask.NetworkInterfaces = append(ecsTask.NetworkInterfaces, aws.StringValue(detail.Value))
						}
					}
				}
			}
		}

		tasks = append(tasks, ecsTask)
	}

	return tasks, nil
}

// getServiceMetrics retrieves CloudWatch metrics for a service
func (a *AWSCollector) getServiceMetrics(serviceName string) (*ServiceMetrics, error) {
	endTime := time.Now()
	startTime := endTime.Add(-1 * time.Hour)

	metrics := &ServiceMetrics{
		ServiceName: serviceName,
		LastUpdated: time.Now(),
	}

	// Get CPU utilization
	cpuParams := &cloudwatch.GetMetricStatisticsInput{
		Namespace:  aws.String("AWS/ECS"),
		MetricName: aws.String("CPUUtilization"),
		Dimensions: []*cloudwatch.Dimension{
			{
				Name:  aws.String("ServiceName"),
				Value: aws.String(serviceName),
			},
			{
				Name:  aws.String("ClusterName"),
				Value: aws.String(a.clusterName),
			},
		},
		StartTime:  aws.Time(startTime),
		EndTime:    aws.Time(endTime),
		Period:     aws.Int64(300), // 5 minutes
		Statistics: []*string{aws.String("Average")},
	}

	cpuResult, err := a.cwClient.GetMetricStatistics(cpuParams)
	if err == nil && len(cpuResult.Datapoints) > 0 {
		// Get the latest datapoint
		latest := cpuResult.Datapoints[len(cpuResult.Datapoints)-1]
		metrics.CPUUtilization = aws.Float64Value(latest.Average)
	}

	// Get Memory utilization
	memoryParams := &cloudwatch.GetMetricStatisticsInput{
		Namespace:  aws.String("AWS/ECS"),
		MetricName: aws.String("MemoryUtilization"),
		Dimensions: []*cloudwatch.Dimension{
			{
				Name:  aws.String("ServiceName"),
				Value: aws.String(serviceName),
			},
			{
				Name:  aws.String("ClusterName"),
				Value: aws.String(a.clusterName),
			},
		},
		StartTime:  aws.Time(startTime),
		EndTime:    aws.Time(endTime),
		Period:     aws.Int64(300),
		Statistics: []*string{aws.String("Average")},
	}

	memoryResult, err := a.cwClient.GetMetricStatistics(memoryParams)
	if err == nil && len(memoryResult.Datapoints) > 0 {
		latest := memoryResult.Datapoints[len(memoryResult.Datapoints)-1]
		metrics.MemoryUtilization = aws.Float64Value(latest.Average)
	}

	return metrics, nil
}

// StreamLiveLogs streams CloudWatch logs for SLIM services
func (a *AWSCollector) StreamLiveLogs(ctx context.Context, services []string, since time.Time, logChan chan<- *LogEntry) error {
	for _, serviceName := range services {
		go a.streamServiceLogs(ctx, serviceName, since, logChan)
	}
	return nil
}

// streamServiceLogs streams logs for a specific service
func (a *AWSCollector) streamServiceLogs(ctx context.Context, serviceName string, since time.Time, logChan chan<- *LogEntry) {
	logGroupName := fmt.Sprintf("/ecs/%s", serviceName)

	// Get log streams for this service
	streams, err := a.logsClient.DescribeLogStreams(&cloudwatchlogs.DescribeLogStreamsInput{
		LogGroupName: aws.String(logGroupName),
		OrderBy:      aws.String("LastEventTime"),
		Descending:   aws.Bool(true),
		Limit:        aws.Int64(5),
	})
	if err != nil {
		log.Printf("Failed to get log streams for %s: %v", serviceName, err)
		return
	}

	for _, stream := range streams.LogStreams {
		go a.streamLogEvents(ctx, logGroupName, aws.StringValue(stream.LogStreamName), since, logChan, serviceName)
	}
}

// streamLogEvents streams log events from a specific log stream
func (a *AWSCollector) streamLogEvents(ctx context.Context, logGroup, logStream string, since time.Time, logChan chan<- *LogEntry, serviceName string) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	var nextToken *string

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			input := &cloudwatchlogs.GetLogEventsInput{
				LogGroupName:  aws.String(logGroup),
				LogStreamName: aws.String(logStream),
				StartTime:     aws.Int64(since.Unix() * 1000),
				NextToken:     nextToken,
			}

			events, err := a.logsClient.GetLogEvents(input)
			if err != nil {
				log.Printf("Failed to get log events: %v", err)
				continue
			}

			for _, event := range events.Events {
				logEntry := &LogEntry{
					Timestamp:   time.Unix(aws.Int64Value(event.Timestamp)/1000, 0),
					Level:       extractLogLevel(aws.StringValue(event.Message)),
					ServiceName: serviceName,
					Message:     aws.StringValue(event.Message),
					LogGroup:    logGroup,
					LogStream:   logStream,
					Region:      a.region,
				}

				select {
				case logChan <- logEntry:
				case <-ctx.Done():
					return
				default:
					// Channel full, skip this entry
				}
			}

			nextToken = events.NextForwardToken
		}
	}
}

// extractLogLevel extracts log level from log message
func extractLogLevel(message string) string {
	message = strings.ToUpper(message)
	if strings.Contains(message, "ERROR") {
		return "ERROR"
	}
	if strings.Contains(message, "WARN") {
		return "WARN"
	}
	if strings.Contains(message, "INFO") {
		return "INFO"
	}
	if strings.Contains(message, "DEBUG") {
		return "DEBUG"
	}
	return "INFO"
}

// StartPeriodicDiscovery starts automatic service discovery
func (a *AWSCollector) StartPeriodicDiscovery(ctx context.Context, interval time.Duration, callback func([]*ECSService)) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Printf("Starting periodic service discovery every %v", interval)

	for {
		select {
		case <-ctx.Done():
			log.Printf("Stopping periodic discovery for region %s", a.region)
			return
		case <-ticker.C:
			services, err := a.DiscoverSLIMServices()
			if err != nil {
				log.Printf("Periodic discovery failed for region %s: %v", a.region, err)
				continue
			}
			
			if callback != nil {
				callback(services)
			}
		}
	}
}