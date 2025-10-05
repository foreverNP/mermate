package ai

import (
	stdctx "context"
	"log"
	"math/rand"
	"strings"
	"time"

	"mermate/internal/lib/context"
	"mermate/internal/lib/logger"
	"mermate/internal/services/ai/grpclient"
)

type Diagram struct {
	Type    string
	Example string
}

var mermaidDiagrams = []Diagram{
	{
		Type: "Flowchart",
		Example: `
		graph TD
		A[Start] --> B{Decision}
		B -->|Yes| C[Proceed]
		B -->|No| D[Stop]
		`,
	},
	{
		Type: "Sequence Diagram",
		Example: `
		sequenceDiagram
		participant Alice
		participant Bob
		Alice->>Bob: Hello Bob, how are you?
		Bob-->>Alice: I'm good, thanks!
		`,
	},
	{
		Type: "Class Diagram",
		Example: `
		classDiagram
		class Animal {
		  +String name
		  +int age
		  +void eat()
		}
		class Dog {
		  +String breed
		  +void bark()
		}
		Animal <|-- Dog
		`,
	},
	{
		Type: "State Diagram",
		Example: `
		stateDiagram
		[*] --> Idle
		Idle --> Processing : start
		Processing --> Idle : stop
		Processing --> Error : error
		Error --> Idle : reset
		`,
	},
	{
		Type: "Entity Relationship Diagram",
		Example: `
		erDiagram
		CUSTOMER ||--o{ ORDER : places
		ORDER ||--|{ LINE-ITEM : contains
		PRODUCT ||--o{ LINE-ITEM : includes
		`,
	},
	{
		Type: "User Journey",
		Example: `
		journey
		title User Journey for Booking a Flight
		section Search
		User searches for flights: 5: User
		System displays search results: 5: System
		section Book
		User selects a flight: 4: User
		System displays booking form: 4: System
		User enters details: 3: User
		System confirms booking: 5: System
		`,
	},
	{
		Type: "Gantt Chart",
		Example: `
		gantt
		title Project Timeline
		dateFormat  YYYY-MM-DD
		section Planning
		Task A :a1, 2024-11-01, 3d
		Task B :after a1, 2d
		section Development
		Task C :2024-11-05, 5d
		Task D :2024-11-10, 3d
		`,
	},
	{
		Type: "Pie Chart",
		Example: `
		pie
		title Distribution of Tasks
		"Completed" : 40
		"In Progress" : 30
		"Pending" : 30
		`,
	},
	{
		Type: "Quadrant Chart",
		Example: `
		quadrantChart
		    title Reach and engagement of campaigns
		    x-axis Low Reach --> High Reach
		    y-axis Low Engagement --> High Engagement
		    quadrant-1 We should expand
		    quadrant-2 Need to promote
		    quadrant-3 Re-evaluate
		    quadrant-4 May be improved
		    Campaign A: [0.3, 0.6]
		    Campaign B: [0.45, 0.23]
		    Campaign C: [0.57, 0.69]
		    Campaign D: [0.78, 0.34]
		    Campaign E: [0.40, 0.34]
		    Campaign F: [0.35, 0.78]
		`,
	},
	{
		Type: "Requirement Diagram",
		Example: `
		requirementDiagram
			
		requirement test_req {
		id: 1
		text: the test text.
		risk: high
		verifymethod: test
		}
			
		functionalRequirement test_req2 {
		id: 1.1
		text: the second test text.
		risk: low
		verifymethod: inspection
		}
			
		performanceRequirement test_req3 {
		id: 1.2
		text: the third test text.
		risk: medium
		verifymethod: demonstration
		}
			
		interfaceRequirement test_req4 {
		id: 1.2.1
		text: the fourth test text.
		risk: medium
		verifymethod: analysis
		}
			
		physicalRequirement test_req5 {
		id: 1.2.2
		text: the fifth test text.
		risk: medium
		verifymethod: analysis
		}
			
		designConstraint test_req6 {
		id: 1.2.3
		text: the sixth test text.
		risk: medium
		verifymethod: analysis
		}
			
		element test_entity {
		type: simulation
		}
			
		element test_entity2 {
		type: word doc
		docRef: reqs/test_entity
		}
			
		element test_entity3 {
		type: "test suite"
		docRef: github.com/all_the_tests
		}
			
			
		test_entity - satisfies -> test_req2
		test_req - traces -> test_req2
		test_req - contains -> test_req3
		test_req3 - contains -> test_req4
		test_req4 - derives -> test_req5
		test_req5 - refines -> test_req6
		test_entity3 - verifies -> test_req5
		test_req <- copies - test_entity2
		`,
	},
	{
		Type: "Gitgraph (Git) Diagram",
		Example: `
		gitGraph
		commit
		branch develop
		commit
		branch feature
		commit
		checkout develop
		merge feature
		`,
	},
	{
		Type: "C4 Diagram",
		Example: `
		C4Context
		  title System Context diagram for Internet Banking System
		  Enterprise_Boundary(b0, "BankBoundary0") {
		    Person(customerA, "Banking Customer A", "A customer of the bank, with personal bank accounts.")
		    Person(customerB, "Banking Customer B")
		    Person_Ext(customerC, "Banking Customer C", "desc")
			
		    Person(customerD, "Banking Customer D", "A customer of the bank, <br/> with personal bank accounts.")
			
		    System(SystemAA, "Internet Banking System", "Allows customers to view information about their bank accounts, and make payments.")
			
		    Enterprise_Boundary(b1, "BankBoundary") {
			
		      SystemDb_Ext(SystemE, "Mainframe Banking System", "Stores all of the core banking information about customers, accounts, transactions, etc.")
			
		      System_Boundary(b2, "BankBoundary2") {
		        System(SystemA, "Banking System A")
		        System(SystemB, "Banking System B", "A system of the bank, with personal bank accounts. next line.")
		      }
			
		      System_Ext(SystemC, "E-mail system", "The internal Microsoft Exchange e-mail system.")
		      SystemDb(SystemD, "Banking System D Database", "A system of the bank, with personal bank accounts.")
			
		      Boundary(b3, "BankBoundary3", "boundary") {
		        SystemQueue(SystemF, "Banking System F Queue", "A system of the bank.")
		        SystemQueue_Ext(SystemG, "Banking System G Queue", "A system of the bank, with personal bank accounts.")
		      }
		    }
		  }
			
		  BiRel(customerA, SystemAA, "Uses")
		  BiRel(SystemAA, SystemE, "Uses")
		  Rel(SystemAA, SystemC, "Sends e-mails", "SMTP")
		  Rel(SystemC, customerA, "Sends e-mails to")
			
		  UpdateElementStyle(customerA, $fontColor="red", $bgColor="grey", $borderColor="red")
		  UpdateRelStyle(customerA, SystemAA, $textColor="blue", $lineColor="blue", $offsetX="5")
		  UpdateRelStyle(SystemAA, SystemE, $textColor="blue", $lineColor="blue", $offsetY="-10")
		  UpdateRelStyle(SystemAA, SystemC, $textColor="blue", $lineColor="blue", $offsetY="-40", $offsetX="-50")
		  UpdateRelStyle(SystemC, customerA, $textColor="red", $lineColor="red", $offsetX="-50", $offsetY="20")
			
		  UpdateLayoutConfig($c4ShapeInRow="3", $c4BoundaryInRow="1")
		`,
	},
	{
		Type: "Mindmap",
		Example: `
		mindmap
		  root((mindmap))
		    Origins
		      Long history
		      ::icon(fa fa-book)
		      Popularisation
		        British popular psychology author Tony Buzan
		    Research
		      On effectiveness<br/>and features
		      On Automatic creation
		        Uses
		            Creative techniques
		            Strategic planning
		            Argument mapping
		    Tools
		      Pen and paper
		      Mermaid
		`,
	},
	{
		Type: "Timeline",
		Example: `
		timeline
		title Project Milestones
		2024-11-01 : Project Kickoff
		2024-11-15 : Phase 1 Complete
		2024-12-01 : Phase 2 Start
		2025-01-15 : Project Launch
		`,
	},
	{
		Type: "xychart",
		Example: `
		xychart-beta
		    title "Sales Revenue"
		    x-axis [jan, feb, mar, apr, may, jun, jul, aug, sep, oct, nov, dec]
		    y-axis "Revenue (in $)" 4000 --> 11000
		    bar [5000, 6000, 7500, 8200, 9500, 10500, 11000, 10200, 9200, 8500, 7000, 6000]
		    line [5000, 6000, 7500, 8200, 9500, 10500, 11000, 10200, 9200, 8500, 7000, 6000]
		`,
	},
	{
		Type: "Microservices Architecture Diagram",
		Example: `
		graph TD;
		subgraph Client
		Browser
		end
			
		subgraph API_Gateway
		API
		end
			
		subgraph Services
		AuthService[Authentication Service]
		ProductService[Product Service]
		CartService[Shopping Cart Service]
		OrderService[Order Service]
		PaymentService[Payment Service]
		NotificationService[Notification Service]
		end
			
		subgraph Databases
		AuthDB[(Authentication DB)]
		ProductDB[(Product DB)]
		CartDB[(Shopping Cart DB)]
		OrderDB[(Order DB)]
		PaymentDB[(Payment DB)]
		end
			
		subgraph Messaging
		Kafka[(Kafka Event Streaming)]
		end
			
		Browser --> API
		API --> AuthService
		API --> ProductService
		API --> CartService
		API --> OrderService
		API --> PaymentService
		API --> NotificationService
			
		AuthService --> AuthDB
		ProductService --> ProductDB
		CartService --> CartDB
		OrderService --> OrderDB
		PaymentService --> PaymentDB
			
		%% gRPC Communication
		AuthService <--> ProductService
		CartService <--> ProductService
		OrderService <--> PaymentService
			
		%% Kafka Event Stream
		ProductService -- Publishes --> Kafka
		CartService -- Subscribes --> Kafka
		OrderService -- Subscribes --> Kafka
		PaymentService -- Subscribes --> Kafka
		NotificationService -- Subscribes --> Kafka
		`,
	},
	{
		Type: "Sequence Diagram - Blog Submission Flow",
		Example: `
		sequenceDiagram
		participant web as Web Browser
		participant blog as Blog Service
		participant account as Account Service
		participant mail as Mail Service
		participant db as Storage
			
		Note over web,db: The user must be logged in to submit blog posts
		web->>+account: Logs in using credentials
		account->>db: Query stored accounts
		db->>account: Respond with query result
			
		alt Credentials not found
		account->>web: Invalid credentials
		else Credentials found
		account->>-web: Successfully logged in
			
		Note over web,db: When the user is authenticated, they can now submit new posts
		web->>+blog: Submit new post
		blog->>db: Store post data
			
		par Notifications
		    blog--)mail: Send mail to blog subscribers
		    blog--)db: Store in-site notifications
		and Response
		    blog-->>-web: Successfully posted
		end
		end
		`,
	},
	{
		Type: "Sankey Diagram",
		Example: `
		sankey-beta
		Bio-conversion,Losses,26.862
		Bio-conversion,Solid,280.322
		Bio-conversion,Gas,81.144
		`,
	},
}

var diagramMap map[string]Diagram

func init() {
	diagramMap = make(map[string]Diagram)
	for _, diagram := range mermaidDiagrams {
		key := "выдай мне " + strings.ToLower(diagram.Type)
		diagramMap[key] = diagram
	}
}

type AIService struct {
	aiServiceClient *grpclient.Client
}

func NewAIService(config Config) *AIService {
	client, err := grpclient.NewClient(config.AIServiceAddr)
	if err != nil {
		log.Fatalf("Failed to create AI service client: %v", err)
	}
	return &AIService{
		aiServiceClient: client,
	}
}

func (s *AIService) GenerateAIResponse(ctx context.Context, input string) (description string, diagram string, err error) {
	// TODO: think about the timeout
	stdctx, cancel := stdctx.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	ctx = context.FromContext(stdctx)

	description, diagram, err = s.aiServiceClient.ProcessPrompt(ctx, input)
	if err != nil {
		logger.New(ctx).Error().Err(err).Msg("Can't reach AI service")
		diagram = getDiagram(input)
		return "По вашему запросу сгенерирована диаграмма", diagram, nil
	}

	return description, diagram, nil
}

func getDiagram(request string) string {
	if request != "" {
		normalizedRequest := strings.ToLower(request)
		if diagram, found := diagramMap[normalizedRequest]; found {
			return diagram.Example
		}
	}

	randomIndex := rand.Intn(len(mermaidDiagrams))
	selectedDiagram := mermaidDiagrams[randomIndex]
	log.Println(selectedDiagram.Type)
	return selectedDiagram.Example
}
