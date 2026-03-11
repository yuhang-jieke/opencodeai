# Goods Table Index Optimization

## TL;DR

> **Quick Summary**: Optimize goods table indexes for better query performance
> 
> **Deliverables**: 
> - Enhanced indexes for common query patterns
> - Performance verification plan
> - Rollback strategy prepared
> 
> **Estimated Effort**: Medium
> **Parallel Execution**: NO - sequential execution required
> **Critical Path**: Analysis → Create → Test → Deploy

---

## Context

### Original Request
Optimize indexes for the goods table to improve query performance

### Table Structure Analysis
- **Target Table**: `goods`
- **Fields**:
  - `id` bigint unsigned (PK, auto-increment)
  - `created_at` datetime(3) 
  - `updated_at` datetime(3)
  - `deleted_at` datetime(3) (soft deletion)
  - `name` varchar(30) -商品名称
  - `price` decimal(10,2) - 商品价格
  - `stock` int - 商品库存
- **Current Indexes**: 
  - `PRIMARY KEY (id)`
  - `KEY idx_goods_deleted_at (deleted_at)`

### Expected Benefits
Improved performance for common query patterns:
- Name-based searches
- Price-range queries
- Time-based sorting
- Stock-based queries

---

## Work Objectives

### Core Objective
Implement strategic indexes to improve performance of commonly used query patterns on the goods table

### Definition of Done
- [ ] New indexes created successfully
- [ ] Query performance improvements verified
- [ ] No regression in write performance beyond tolerable threshold
- [ ] Rollback plan ready and tested

### Must Have
- Improved read performance for critical queries
- Proper ordering of columns in compound indexes
- Indexes compatible with soft deletion pattern
- Performance metrics recorded before and after

### Must NOT Have (Guardrails)
- Duplicate overlapping indexes
- Indexes causing significant write performance degradation 
- Indexes that conflict with existing queries

---

## Verification Strategy (MANDATORY)

> **ZERO HUMAN INTERVENTION** — ALL verification is automated. No exceptions.

### Performance Baseline Measurement
- Record current query performance before changes
- Measure execution times of common query patterns

### Testing Framework
- Compare query execution plans (EXPLAIN) before and after
- Measure query execution times
- Monitor system performance metrics

---

## Execution Strategy

Sequential execution for safety - each step must complete successfully before proceeding to the next. Index creation is cumulative and depends on previous success.

```
Step 1 (Immediate): Baseline metrics collection 
├── Task 1: Record current performance metrics [quick]

Step 2 (After baseline): Create optimized indexes
├── Task 2: Add name+delete_at index [quick] 
├── Task 3: Add created_at+delete_at index [quick]
├── Task 4: Add price+delete_at index [quick]
├── Task 5: Add stock+delete_at index [quick]

Step 3 (After index creation): Verification
├── Task 6: Verify index creation success [quick]
├── Task 7: Test query patterns with new indexes [quick]
├── Task 8: Compare performance with baseline [quick]

Final (Verification): Compliance & Completion
├── Task F1: Verify no unwanted side effects [quick]
├── Task F2: Document final index structure [quick]
```

---

## TODOs

- [ ] 1. Baseline Metrics Collection

  **What to do**:
  - Record execution times before adding new indexes
  - Gather EXPLAIN output for key select queries
  - Note current database load

  **Must NOT do**:
  - Make any table structure changes

  **Recommended Agent Profile**:
  > For performance metrics and comparison
  - **Category**: `quick`
    - Reason: Simple SQL commands to measure performance
  - **Skills**: []
    - No special skills needed for baseline capture

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Parallel Group**: Sequential (cannot start until baseline collected)
  - **Blocks**: [Tasks 2, 3, 4, 5, 6, 7, 8] 
  - **Blocked By**: None (can start immediately)

  **References** (CRITICAL - Be Exhaustive):

  **Pattern References** (existing code to follow):
  - `SHOW INDEX FROM goods` to understand current indexes

  **API/Type References** (queries to optimize):
  - Common patterns: `WHERE name = ? AND deleted_at IS NULL`
  - Time sorting: `ORDER BY created_at DESC WHERE deleted_at IS NULL`
  - Price ranges: `WHERE price BETWEEN ? AND ? AND deleted_at IS NULL`

  **Test References** (performance measurements):
  - `EXPLAIN` output for critical queries before changes

  **Acceptance Criteria**:
  - [ ] Performance baseline of current query execution
  - [ ] EXPLAIN output captured for key queries
  - [ ] System load measured before changes

  **QA Scenarios (MANDATORY — task is INCOMPLETE without these)**:

  ```
  Scenario: Performance baseline capture
    Tool: Bash (mysql client) / interactive_bash
    Preconditions: Current database operational state
    Steps:
      1. Connect to DB using appropriate connection params
      2. Execute basic SELECT to warm cache
      3. Use EXPLAIN and timing for key query patterns
    Expected Result: All baseline measurements collected
    Failure Indicators: Unable to establish DB connection, timeout
    Evidence: .sisyphus/evidence/task-1-baseline.{txt}

  Scenario: Current index structure verification
    Tool: Bash
    Preconditions: DB access
    Steps:
      1. SHOW INDEX FROM goods
      2. Record current indexes
    Expected Result: Index list properly recorded
    Evidence: .sisyphus/evidence/task-1-index-verification.{txt}
  ```

  **Evidence to Capture**:
  - [ ] Each evidence file named: task-1-baseline*.txt
  - [ ] Including current performance measures
  - [ ] Including EXPLAIN outputs

  **Commit**: NO (groups with others)

---

- [ ] 2. Add name-deleted_at index

  **What to do**:
  - Create composite index on (name, deleted_at)
  - This supports queries like: WHERE name = ? AND deleted_at IS NULL

  **Must NOT do**:
  - Create duplicate or conflicting indexes
  - Block table during index creation without caution

  **Recommended Agent Profile**:
  > For database schema modification
  - **Category**: `quick`
    - Reason: Single ALTER command
  - **Skills**: []
    - Standard database command execution

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Parallel Group**: Step 2 (Sequential with other indexes)
  - **Blocks**: Tasks [6, 7, 8]
  - **Blocked By**: Task 1 (baseline)

  **References** (CRITICAL - Be Exhaustive):

  **Pattern References** (existing code to follow):
  - Current idx_goods_deleted_at pattern to maintain consistency
  - Naming convention guidelines

  **API/Type References** (indexes to create):
  - Name lookup: `(name, deleted_at)` - for WHERE name = ? AND deleted_at IS NULL 

  **Test References** (existing tests):
  - No existing database tests to consider

  **Acceptance Criteria**:
  - [ ] Index successfully created: `idx_name_deleted_at`
  - [ ] SHOW INDEX confirms the new index exists
  - [ ] Query pattern (name + deleted_at filter) shows improved performance

  **QA Scenarios (MANDATORY — task is INCOMPLETE without these)**:

  ```
  Scenario: Create name+deleted_at index
    Tool: Bash with MySQL client
    Preconditions: Connected to database, baseline measurement complete
    Steps:
      1. Execute ALTER TABLE goods ADD INDEX idx_name_deleted_at (name, deleted_at);
      2. Verify index creation with SHOW INDEX FROM goods;
    Expected Result: Index idx_name_deleted_at exists in database
    Failure Indicators: Error during ALTER TABLE or index creation fails
    Evidence: .sisyphus/evidence/task-2-name-index-creation.{txt}

  Scenario: Verify name index for lookup queries
    Tool: Bash
    Preconditions: Index created successfully
    Steps:
      1. EXPLAIN SELECT with: WHERE name = 'iPhone' AND deleted_at IS NULL
      2. Check if new index is used in execution plan
    Expected Result: Query uses idx_name_deleted_at
    Evidence: .sisyphus/evidence/task-2-name-query-test.{txt}
  ```

  **Evidence to Capture**:
  - [ ] Each evidence file named: task-2-name-index*
  - [ ] Showing successful index creation
  - [ ] Showing improved query execution plan

  **Commit**: NO (groups with others)

---

- [ ] 3. Add created_at-deleted_at index

  **What to do**:
  - Create composite index on (created_at, deleted_at)
  - This supports: ORDER BY created_at WHERE deleted_at IS NULL

  **Must NOT do**:
  - Impact write performance significantly
  - Use inappropriate column order

  **Recommended Agent Profile**:
  > For database schema modification
  - **Category**: `quick`
    - Reason: Single ALTER command
  - **Skills**: []
    - Standard database command execution

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Parallel Group**: Step 2 (Sequential after Task 2)
  - **Blocks**: Tasks [6, 7, 8]
  - **Blocked By**: Task 2 (name index)

  **References** (CRITICAL - Be Exhaustive):

  **Pattern References** (existing code to follow):
  - Ordering of fields in composite indexes matters - most selective first when possible

  **API/Type References** (indexes to create):
  - Time sorting: `(created_at, deleted_at)` - for ORDER BY created_at WHERE deleted_at IS NULL

  **Test References** (existing tests):
  - No existing database tests to consider

  **Acceptance Criteria**:
  - [ ] Index successfully created: `idx_created_at_deleted_at`
  - [ ] SHOW INDEX confirms the new index exists
  - [ ] Sort queries (created_at + deleted_at) show improved performance

  **QA Scenarios (MANDATORY — task is INCOMPLETE without these)**:

  ```
  Scenario: Create created_at+deleted_at index
    Tool: Bash with MySQL client
    Preconditions: Connected to database
    Steps:
      1. Execute ALTER TABLE goods ADD INDEX idx_created_at_deleted_at (created_at, deleted_at);
      2. Verify index creation with SHOW INDEX FROM goods;
    Expected Result: Index idx_created_at_deleted_at exists
    Failure Indicators: Error during ALTER TABLE or index creation fails
    Evidence: .sisyphus/evidence/task-3-time-index-creation.{txt}

  Scenario: Verify created_at index for sort queries
    Tool: Bash
    Preconditions: Index created successfully
    Steps:
      1. EXPLAIN SELECT with: WHERE deleted_at IS NULL ORDER BY created_at DESC
      2. Check if new index is used in execution plan
    Expected Result: Query uses idx_created_at_deleted_at for sorting
    Evidence: .sisyphus/evidence/task-3-time-sort-test.{txt}
  ```

  **Evidence to Capture**:
  - [ ] Each evidence file named: task-3-created-at-index*
  - [ ] Showing successful index creation
  - [ ] Showing improved query performance for created_at sorts

  **Commit**: NO (groups with others)

---

- [ ] 4. Add price-deleted_at index

  **What to do**:
  - Create composite index on (price, deleted_at) 
  - This supports price-range queries with soft-delete filtering

  **Must NOT do**:
  - Interfere with existing price or stock operations
  - Exceed reasonable disk usage

  **Recommended Agent Profile**:
  > For database schema modification
  - **Category**: `quick`
    - Reason: Single ALTER command
  - **Skills**: []
    - Standard database command execution

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Parallel Group**: Step 2 (Sequential after Task 3)
  - **Blocks**: Tasks [6, 7, 8]
  - **Blocked By**: Task 3 (created_at index)

  **References** (CRITICAL - Be Exhaustive):

  **Pattern References** (existing code to follow):
  - Consistent naming convention: field1_field2_pattern

  **API/Type References** (indexes to create):
  - Price queries: `(price, deleted_at)` - for WHERE price BETWEEN ? AND ? AND deleted_at IS NULL

  **Test References** (existing tests):
  - No existing database tests to consider

  **Acceptance Criteria**:
  - [ ] Index successfully created: `idx_price_deleted_at`
  - [ ] SHOW INDEX confirms the new index exists
  - [ ] Price range queries (price + deleted_at filter) show improved performance

  **QA Scenarios (MANDATORY — task is INCOMPLETE without these)**:

  ```
  Scenario: Create price+deleted_at index
    Tool: Bash with MySQL client
    Preconditions: Connected to database
    Steps:
      1. Execute ALTER TABLE goods ADD INDEX idx_price_deleted_at (price, deleted_at);
      2. Verify index creation with SHOW INDEX FROM goods;
    Expected Result: Index idx_price_deleted_at exists
    Failure Indicators: Error during ALTER TABLE or index creation fails
    Evidence: .sisyphus/evidence/task-4-price-index-creation.{txt}

  Scenario: Verify price index for range queries  
    Tool: Bash
    Preconditions: Index created successfully
    Steps:
      1. EXPLAIN SELECT with: WHERE price BETWEEN 100 AND 500 AND deleted_at IS NULL
      2. Check if new index is used in execution plan
    Expected Result: Query uses idx_price_deleted_at 
    Evidence: .sisyphus/evidence/task-4-price-query-test.{txt}
  ```

  **Evidence to Capture**:
  - [ ] Each evidence file named: task-4-price-index*
  - [ ] Showing successful index creation
  - [ ] Showing improved query performance for price ranges

  **Commit**: NO (groups with others)

---

- [ ] 5. Add stock-deleted_at index

  **What to do**:
  - Create composite index on (stock, deleted_at)
  - This supports stock level queries with soft-delete filtering

  **Must NOT do**:
  - Cause significant overhead for inventory updates
  - Conflict with existing stock queries

  **Recommended Agent Profile**:
  > For database schema modification
  - **Category**: `quick`
    - Reason: Single ALTER command  
  - **Skills**: []
    - Standard database command execution

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Parallel Group**: Step 2 (Sequential after Task 4)
  - **Blocks**: Tasks [6, 7, 8]
  - **Blocked By**: Task 4 (price index)

  **References** (CRITICAL - Be Exhaustive):

  **Pattern References** (existing code to follow):
  - Consistent naming: field_field_pattern

  **API/Type References** (indexes to create):
  - Stock queries: `(stock, deleted_at)` - for WHERE stock > ? AND deleted_at IS NULL

  **Test References** (existing tests):
  - No existing database tests to consider

  **Acceptance Criteria**:
  - [ ] Index successfully created: `idx_stock_deleted_at`
  - [ ] SHOW INDEX confirms the new index exists
  - [ ] Stock queries (stock + deleted_at filter) show improved performance

  **QA Scenarios (MANDATORY — task is INCOMPLETE without these)**:

  ```
  Scenario: Create stock+deleted_at index
    Tool: Bash with MySQL client
    Preconditions: Connected to database
    Steps:
      1. Execute ALTER TABLE goods ADD INDEX idx_stock_deleted_at (stock, deleted_at);
      2. Verify index creation with SHOW INDEX FROM goods;
    Expected Result: Index idx_stock_deleted_at exists
    Failure Indicators: Error during ALTER TABLE or index creation fails
    Evidence: .sisyphus/evidence/task-5-stock-index-creation.{txt}

  Scenario: Verify stock index for query patterns
    Tool: Bash  
    Preconditions: Index created successfully
    Steps:
      1. EXPLAIN SELECT with: WHERE stock <= 10 AND deleted_at IS NULL
      2. Check if new index is used in execution plan
    Expected Result: Query uses idx_stock_deleted_at
    Evidence: .sisyphus/evidence/task-5-stock-query-test.{txt}
  ```

  **Evidence to Capture**:
  - [ ] Each evidence file named: task-5-stock-index*
  - [ ] Showing successful index creation  
  - [ ] Showing improved query performance for stock queries

  **Commit**: NO (groups with others)

---

- [ ] 6. Verify All Indexes Created Successfully

  **What to do**:
  - Confirm all indexes were created successfully
  - Validate that original indexes remain intact

  **Must NOT do**:
  - Miss any indexing errors that occurred

  **Recommended Agent Profile**:
  > For validation and verification
  - **Category**: `quick`
    - Reason: Verifying existing state
  - **Skills**: []
    - Standard verification tools

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Parallel Group**: Step 3
  - **Blocks**: Tasks [7, 8]
  - **Blocked By**: Tasks 2, 3, 4, 5 (all new indexes)

  **References** (CRITICAL - Be Exhaustive):

  **Pattern References** (database verification):
  - SHOW INDEX command to verify structure

  **API/Type References** (indexes to expect):
  - Expected indexes: PRIMARY, idx_goods_deleted_at, idx_name_deleted_at, idx_created_at_deleted_at, 
                      idx_price_deleted_at, idx_stock_deleted_at

  **Acceptance Criteria**:
  - [ ] All new indexes present in database
  - [ ] No existing indexes were accidentally dropped
  - [ ] No naming conflicts

  **QA Scenarios (MANDATORY — task is INCOMPLETE without these)**:

  ```
  Scenario: Verify all indexes exist
    Tool: Bash with MySQL client
    Preconditions: All index creation attempts completed
    Steps:
      1. Show all indexes for goods table
      2. Verify presence and names of expected indexes
    Expected Result: All expected indexes visible in the database
    Evidence: .sisyphus/evidence/task-6-all-indexes-verification.{txt}

  Scenario: Validate table integrity
    Tool: Bash  
    Preconditions: Current table state
    Steps:
      1. SELECT COUNT(*) from goods table
      2. Verify table is functioning normally
    Expected Result: Same row count as before index changes, no errors
    Evidence: .sisyphus/evidence/task-6-table-integrity.{txt}
  ```

  **Evidence to Capture**:
  - [ ] Each evidence file named: task-6-validation*
  - [ ] Showing all indexes are present as expected
  - [ ] Showing table integrity preserved

  **Commit**: NO (groups with others)

---

- [ ] 7. Test Query Performance with New Indexes

  **What to do**:
  - Execute key queries to test new indexes
  - Compare execution plans with original baseline from Task 1

  **Must NOT do**:
  - Test queries that don't represent real-world usage
  - Draw conclusions without proper comparison

  **Recommended Agent Profile**:
  > For performance testing and comparison
  - **Category**: `quick`
    - Reason: Running EXPLAIN/execution comparisons
  - **Skills**: []
    - Performance analysis tools

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Parallel Group**: Step 3 
  - **Blocks**: Task 8
  - **Blocked By**: Task 6 (verification)

  **References** (CRITICAL - Be Exhaustive):

  **Pattern References** (common query types to optimize):
  - Name search: WHERE name = ? AND deleted_at IS NULL
  - Time sort: WHERE deleted_at IS NULL ORDER BY created_at DESC
  - Price range: WHERE price BETWEEN ? AND ? AND deleted_at IS NULL
  - Stock query: WHERE stock <= ? AND deleted_at IS NULL

  **API/Type References** (expected behavior):
  - Queries should now utilize new indexes effectively

  **Acceptance Criteria**:
  - [ ] Name search queries use idx_name_deleted_at index
  - [ ] Time sort queries use idx_created_at_deleted_at index
  - [ ] Price range queries use idx_price_deleted_at index
  - [ ] Stock queries use idx_stock_deleted_at index

  **QA Scenarios (MANDATORY — task is INCOMPLETE without these)**:

  ```
  Scenario: Test name search with new index
    Tool: Bash with MySQL client
    Preconditions: All indexes created successfully
    Steps:
      1. EXPLAIN SELECT * FROM goods WHERE name = 'iPhone' AND deleted_at IS NULL
      2. Verify idx_name_deleted_at is used
    Expected Result: Query execution plan shows idx_name_deleted_at used
    Evidence: .sisyphus/evidence/task-7-name-query-test.{txt}

  Scenario: Test time sort with new index
    Tool: Bash
    Preconditions: All indexes created
    Steps:
      1. EXPLAIN SELECT * FROM goods WHERE deleted_at IS NULL ORDER BY created_at DESC LIMIT 10
      2. Verify idx_created_at_deleted_at is used for sorting
    Expected Result: Query uses idx_created_at_deleted_at for ordering
    Evidence: .sisyphus/evidence/task-7-time-sort-test.{txt}
      
  Scenario: Test price range with new index
    Tool: Bash
    Preconditions: All indexes created
    Steps:
      1. EXPLAIN SELECT * FROM goods WHERE price BETWEEN 100 AND 500 AND deleted_at IS NULL
      2. Verify idx_price_deleted_at is used
    Expected Result: Query execution plan shows idx_price_deleted_at used
    Evidence: .sisyphus/evidence/task-7-price-query-test.{txt}
      
  Scenario: Test stock query with new index
    Tool: Bash
    Preconditions: All indexes created
    Steps:
      1. EXPLAIN SELECT * FROM goods WHERE stock <= 10 AND deleted_at IS NULL
      2. Verify idx_stock_deleted_at is used
    Expected Result: Query execution plan shows idx_stock_deleted_at used
    Evidence: .sisyphus/evidence/task-7-stock-query-test.{txt}
  ```

  **Evidence to Capture**:
  - [ ] Each evidence file named: task-7-query-performance*
  - [ ] Showing improved use of new indexes
  - [ ] Performance metrics comparisons

  **Commit**: NO (groups with others)

---

- [ ] 8. Performance Comparison Report

  **What to do**:
  - Compile before-and-after performance metrics
  - Document results and recommendations for future

  **Must NOT do**:
  - Publish conclusions without sufficient evidence
  - Ignore any degradation in performance

  **Recommended Agent Profile**:
  > For reporting and documentation
  - **Category**: `writing`
    - Reason: Compiling results and documentation
  - **Skills**: []
    - Documentation tools

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Parallel Group**: Step 3
  - **Blocks**: None (final step)
  - **Blocked By**: Task 7 (performance testing)

  **References** (CRITICAL - Be Exhaustive):

  **Pattern References** (performance reports to follow):
  - Include baseline vs. after comparison metrics

  **Test References** (measurements to report):
  - Execution times and query plans before vs. after
  - Index utilization verification

  **Acceptance Criteria**:
  - [ ] Complete performance comparison report available
  - [ ] Clear improvements demonstrated for key queries
  - [ ] Any performance degradation noted with justification

  **QA Scenarios (MANDATORY — task is INCOMPLETE without these)**:

  ```
  Scenario: Final performance comparison report
    Tool: Output/Documentation
    Preconditions: All performance test results available
    Steps:
      1. Gather all evidence files from previous tasks
      2. Compile comprehensive comparison report
      3. Document improvements achieved
    Expected Result: Complete performance comparison available
    Evidence: .sisyphus/evidence/task-8-final-report.{txt}
  ```

  **Evidence to Capture**:
  - [ ] Final compilation file: task-8-performance-comparison.txt
  - [ ] Documenting improvements in queries
  - [ ] Summary of index effectiveness

  **Commit**: YES
  - Message: `db: optimize goods table indexes for common query patterns`
  - Files: Performance reports

---

## Final Verification Wave (MANDATORY — after ALL implementation tasks)

> 4 review agents run in SEQUENTIAL. All must APPROVE. Rejection → fix → re-run.

- [ ] F1. **Index Compliance Audit** — `deep`
  Review final index structure against requirements. Verify all requested indexes were created. Check no unintended indexes exist. Validate naming compliance with conventions.
  Output: `Expected Indexes [N/N] | Naming Compliance [Y/N] | Extra Indexes [Y/N] | VERDICT: APPROVE/REJECT`

- [ ] F2. **Performance Verification** — `unspecified-high`
  Re-test all critical queries. Ensure indexes are utilized. Check execution times improved significantly. Verify no degradation in important operations. Test representative workload.
  Output: `Name Query Perf [IMPROVED/DEGRADED] | Time Sort Perf [IMPROVED/DEGRADED] | Price Query Perf [IMPROVED/DEGRADED] | Stock Query Perf [IMPROVED/DEGRADED] | VERDICT`

- [ ] F3. **System Impact Assessment** — `quick`
  Verify system stability after indexing. Check INSERT/UPDATE performance hasn't degraded significantly. Monitor database engine stats. Verify table integrity maintained.
  Output: `Write Perf [OK/ISSUES] | System Metrics [NORMAL/ISSUES] | Table Integrity [OK/CORRUPT] | VERDICT`

- [ ] F4. **Scope Fidelity Check** — `deep`
  Review all tasks executed according to plan. Check all deliverables completed. Validate no scope creep occurred. Confirm original objectives were met.
  Output: `Tasks [N/N compliant] | Scope Creep [NONE/ISSUES] | Objectives [MET/PARTIAL/MISSED] | VERDICT`

---

## Commit Strategy

- **1**: `db(index): optimize goods table indexes for performance` — sql changes, performance benchmarks

---

## Success Criteria

### Verification Commands
```sql
SHOW INDEX FROM goods;  # Expected: 6+ indexes including new compound ones
EXPLAIN SELECT * FROM goods WHERE name = 'test' AND deleted_at IS NULL;  # Expected: Uses idx_name_deleted_at
EXPLAIN SELECT * FROM goods WHERE deleted_at IS NULL ORDER BY created_at DESC; # Expected: Uses idx_created_at_deleted_at
```

### Final Checklist
- [ ] All critical query patterns optimized
- [ ] Indexes properly ordered for most selective queries first
- [ ] Write performance impact within acceptable limits
- [ ] Database load remained reasonable after indexing
- [ ] All baseline performance goals met or exceeded