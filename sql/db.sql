-- SQL script to create a new database named 'compan_db' 
CREATE DATABASE compan_db;

-- create table

CREATE TABLE employees(
    employee_id INT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(100) NOT NULL,
    department VARCHAR(50),
    salary DECIMAL(10,2),
    hire_date  DATE

)

-- Insert Sample Data 

INSERT INTO employees (name,department,salary,hire_date) VALUES
("ALICE","HR",60000,"2020-01-15"),
("BOB","IT",75000,"2019-03-22"),
("CHARLIE","FINANCE",80000,"2018-07-30"),
("DAVID","IT",72000,"2021-11-12"),
("EVE","HR",65000,"2022-05-19");


-- UPDATE DATA

UPDATE employees SET salary=72000 WHERE name="BOB";



--ALTER TABLE

ALTER TABLE employees ADD email VARCHAR(100);

--MODIFY COLUMN

ALTER TABLE employees MODIFY COLUMN department VARCHAR(100);

--RENAME COLUMN
ALTER TABLE employees RENAME COLUMN hire_date TO joining_date;

--DROP COLUMN
ALTER TABLE employees DROP COLUMN email;


--DELETE DATA
DELETE FROM employees WHERE name="EVE";

--DROP TABLE
DROP TABLE employees;


--DROP DATABASE
DROP DATABASE compan_db;



-- DELETE ,TRUNCATE, DROP DIFFERENCE

-- DELETE removes rows one at a time and logs each deletion. It can be rolled back.

-- TRUNCATE removes all rows in a table by deallocating the data pages it remove 
-- rows from table but not remove the table . It cannot be rolled back in some databases.

-- DROP removes the entire table structure and its data. It cannot be rolled back.

TRUNCATE TABLE employees;

-- INDEXING 

CREATE INDEX idx_department ON employees(department);



-- COMPOSITE INDEX

CREATE INDEX idx_dept_salary ON employees(department,salary);




--FOREIGN KEY

CREATE TABLE departments(
    department_id INT PRIMARY KEY AUTO_INCREMENT,
    department_name VARCHAR(100) NOT NULL
);

CREATE TABLE employees(
    employee_id INT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(100) NOT NULL,
    department_id INT,
    salary DECIMAL(10,2),
    hire_date DATE,
    FOREIGN KEY (department_id) REFERENCES departments(department_id)
);


| dept_id | dept_name |
| ------- | --------- |
| 1       | HR        |
| 2       | IT        |
| 3       | Finance   |
| 4       | Sales     |



| emp_id | emp_name | dept_id |
| ------ | -------- | ------- |
| 101    | Alice    | 1       |
| 102    | Bob      | 2       |
| 103    | Charlie  | 3       |
| 104    | David    | NULL    |


In Short:

DDL → structure (CREATE, ALTER, DROP)

DML → data (INSERT, UPDATE, DELETE)

DQL → query (SELECT)

DCL → permissions (GRANT, REVOKE)

TCL → transactions (COMMIT, ROLLBACK)



--- JOINS

-- INNER JOIN
--Most often, joins are between a Primary Key in one table and a Foreign Key
select e.emp_name, d.dept_name from employees e INNER JOIN departments d ON
e.dept_id=d.dept_id;

-- LEFT JOIN
select e.emp_name d.dept_name from employee e LEFT JOIN departments d ON
e.dept_id=d.dept_id;

-- RIGHT JOIN
select e.emp_name, d.dept_name from employee e RIGHT JOIN departments d ON 
e.dept_id=d.dept_id;

-- FULL JOIN

select e.emp_name, d.dept_name from employee e FULL OUTER JOIN departments d ON 
e.dept_id=d.dept_id;

-- SELF JOIN

select e1.emp_name AS Employee, e2.emp_name AS Manager
FROM employee e1 JOIN employee e2 ON e1.manager_id=e2.emp_id;



--SELECT QUERYS

--select all coloumns
select * from employees



--total number of employees

SELECT COUNT(*) AS total_employees from employees

--Distinct
SELECT DISTINCT job_title from employees


--employee hired in 2023

select name,hire_data
from employees where year(hire_data)=2023;



-- order employes

select name, salary from employees order by salary desc;

--top 5 highest salaries

select name,salary from employees order by salary desc limit 5;

--average salary by department


select departement_id ,AVG(salary) AS avg_salary from employees GROUP BY department_id;


--find department with more than 10 employees

select department_id COUNT(*) AS total from employees GROUP BY department_id HAVING COUNT(*)>10;


---employee whose name start with "A"

select name from employees where name like 'A%';


--find second highest salary

select max(salary) AS second_highest from employees where salary<(select max(salary) from employees);


--- find the nth highest salary important

select DISTINCT salary from employees e1 where 3=(
    select count(distinct salary) from employees e2 where e2.salary>=e1.salary
);



-- pagination
SELECT *
FROM employees
ORDER BY employee_id
LIMIT 10 OFFSET 0;

-- Page 2 (next 10 rows)
SELECT *
FROM employees
ORDER BY employee_id
LIMIT 10 OFFSET 10;

-- Page 3 (next 10 rows)
SELECT *
FROM employees
ORDER BY employee_id
LIMIT 10 OFFSET 20;

--duplicate salary

select salary count(*) AS num_people from employees GROUP BY salary HAVING count(*)>1;




-- Start transaction
BEGIN TRANSACTION;

UPDATE employees
SET salary = salary + 5000
WHERE department = 'Sales';

SAVEPOINT before_bonus;

UPDATE employees
SET salary = salary + 2000
WHERE department = 'HR';

-- Rollback to savepoint
ROLLBACK TO before_bonus;

-- Commit the remaining transaction
COMMIT;


-- Grant privileges
GRANT SELECT, INSERT ON employees TO john;

-- Revoke privileges
REVOKE INSERT ON employees FROM john;


-- A Common Table Expression (CTE) is a temporary, named result set in SQL that you can reference within a single SELECT, INSERT, UPDATE, or DELETE statement.
-- It’s often used to make complex queries easier to read and maintain, especially when dealing with subqueries or recursive queries.

🔍 Syntax
WITH cte_name AS (
    SELECT column1, column2, ...
    FROM table_name
    WHERE condition
)
SELECT *
FROM cte_name
WHERE another_condition;

-- 💡 Key Points

-- Defined using the WITH keyword.

-- Exists only for the duration of the statement that follows it.

-- Can be referenced multiple times in the main query.

-- Makes queries more readable and modular than deeply nested subqueries.

🧱 Example: Simple CTE
WITH SalesCTE AS (
    SELECT employee_id, SUM(amount) AS total_sales
    FROM sales
    GROUP BY employee_id
)
SELECT employee_id
FROM SalesCTE
WHERE total_sales > 10000;


--👉 Here, SalesCTE is a temporary result that calculates total sales per employee, and the main query filters employees with sales above 10,000.


--A view is a virtual table created from a SELECT query.

--It does not store actual data (except materialized views) — it stores the query definition.

--Example:

CREATE VIEW active_users AS
SELECT name, email FROM users WHERE status='ACTIVE';


--Now you can query it like a table:

SELECT * FROM active_users;