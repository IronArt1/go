// starts Docker containers with logs:
$ docker compose up

// creates a Kafka topic
$ docker exec -it kafka-1 /opt/kafka/bin/kafka-topics.sh --create --topic teacher-saving-queue --partitions 1 --replication-factor 3 --bootstrap-server kafka-1:29092 

// start a consumer:
$ go run internal/consumer/consumer.go

// an example of student's JSON is:
[
    {"first_name": "John", "last_name": "Doe", "email": "john.doe1@example.com", "class": "10A"}
]

// an example of teacher's JSON is:
[
    {"first_name": "Emma", "last_name": "Smith", "email": "emma.smith@example.com", "class": "10A", "subject": "Mathematics"}
]

//  an example of exec's JSON is:
[
    {
        "first_name": "Alice",
        "last_name": "Smith",
        "email": "alice.smith@example.com",
        "username": "alice.smith",
        "password": "securepassword1",
        "role": "admin"
    }
]

// for tests integration/functional run:
$ go test -v ./integration

// unit tests are:
$ go test -v ./internal/repository/sqlconnect/
$ go test -v ./pkg/utils/

// an example of works with channels
// includes patterns of PoolOfWorkers and RateLimiter
$ go run ./channelsExample.go

// an example of work with Slices/Maps
$ ./slicesExample.go

