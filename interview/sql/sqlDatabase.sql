/*

Difference between SQL and NOSQL
                        SQL                                                   NOSQL
1. Data Model  ===> Structured tabular                                 Flexible Various models(key value,document,graph,column-family)
2. Schema      ===> Fixed Schema(predefined columns & data types)      Schema-less(dynamic structure)
3. Scalability ===> Vertically Scalable(adding more CPU/RAM to         Horizontally Scalable(adding more servers to distribute data)
                    a single Server)
4. ACID Compliance ==> Strict ACID(Atomicity Consistency,              BASE(basically Available,Soft state,Eventually consistent)
                        Isolation,Durability)
5. JOINs Support   ===> Support complex joins between tables           Usually does not support joins (optimized for fast reads/write)
6. Query Language  ===> Uses SQL(Structed Query Language)              Uses various query Methods(eg JSON based queries,key-value lookup)
7. Best For       ===>  Complex transaction banking,enterprise         Real-time apps, Big Data IOT,Social Media,unstructed data
                        application
8. Ex             ==> MYSQL PostgresSQL                                Mongodb(Document) Redis(key-value)



Difference between SQL and POSTGRES

✅ Supports Advanced Indexing (GIN, BRIN, B-Tree) for faster queries
✅ JSON & NoSQL Support (stores semi-structured data like MongoDB)
✅ Concurrency Control (MVCC – Multiple Versions for faster transactions)
✅ Highly Extensible (custom functions, stored procedures in Python, JavaScript, etc.)
✅ Replication & High Availability (supports read scaling and failover mechanisms)


Key Features of Redis
✅ In-Memory Storage – Data is stored in RAM for lightning-fast access.
✅ Key-Value Store – Stores data as key-value pairs, like a dictionary.
✅ Supports Multiple Data Structures – Strings, Lists, Hashes, Sets, Sorted Sets, Bitmaps, HyperLogLogs.
✅ Persistence Options – Can save data to disk using RDB (snapshot) or AOF (append-only file).
✅ Pub/Sub Messaging – Supports publish/subscribe for real-time notifications.
✅ High Availability – Master-slave replication and clustering for failover.
✅ Atomic Operations – Supports transactions using MULTI, EXEC, WATCH.

2️⃣ Why is Redis So Fast?
1️⃣ In-Memory Storage – No disk read/write delays.
2️⃣ Single-Threaded but Non-Blocking – Uses event-driven architecture for efficiency.
3️⃣ Optimized Data Structures – Uses efficient algorithms to store and retrieve data.



SQL Commands
SQL is divided into different categories:

DDL (Data Definition Language) – Defines database structure

CREATE TABLE – Creates a new table
ALTER TABLE – Modifies table structure
DROP TABLE – Deletes a table
DML (Data Manipulation Language) – Modifies data

INSERT INTO – Adds new records
UPDATE – Modifies existing records
DELETE – Removes records
DQL (Data Query Language) – Retrieves data

SELECT – Fetches data from tables
WHERE – Filters records
ORDER BY – Sorts results
GROUP BY – Groups data
DCL (Data Control Language) – Grants and revokes permissions

GRANT – Provides user access
REVOKE – Removes user access
TCL (Transaction Control Language) – Manages transactions

COMMIT – Saves transaction permanently
ROLLBACK – Reverts changes
SAVEPOINT – Creates a transaction checkpoint








*/