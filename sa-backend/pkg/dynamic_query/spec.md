# Dynamic Query

This feature allows querying models using a simple string-based filter expression that is translated into SQL.
Also supports pagination and ordering.

---

## Checklist

Implemented:

* [x] Parser
* [x] Validator
* [x] Builder

---

## Overview

* **Pagination**: Limit and offset control.
* **Ordering**: Sort results by one or more columns.
* **Filtering**: Use a human-readable string expression to define filtering conditions.

---

## Expression Grammar (BNF)

```
Expression  := OrExpr
OrExpr      := AndExpr ("OR" AndExpr)*
AndExpr     := Condition ("AND" Condition)*
Condition   := column operator value
```

### Operators

| Type   | Supported Operators                     |
| ------ | --------------------------------------- |
| String | `=`, `!=`, `~` (LIKE, case-insensitive) |
| Number | `=`, `!=`, `<`, `<=`, `>`, `>=`         |
| Other  | `=`, `!=`                               |

> `~` will be translated into a `LIKE '%value%'` expression.
> `nil` values are **not** supported at this time.
> converting from float to int is **not** allowed.

---

## Relationships

* **Has One**: Target table has a foreign key pointing to the current table.
* **Has Many**: Target table has a foreign key pointing to the current table.
* **Belongs To**: Current table has a foreign key pointing to the target table.
* **Many To Many**: Join table connects the current table and target table.

---

## Examples

### Has One

Expression:

```
address.postcode = '30000'
```

SQL:

```sql
SELECT users.* FROM users
WHERE EXISTS (
    SELECT 1 FROM addresses
    WHERE addresses.user_id = users.id
      AND addresses.postcode = '30000'
);
```

### Has Many

Expression:

```
posts.name ~ 'golang'
```

SQL:

```sql
SELECT users.* FROM users
WHERE EXISTS (
    SELECT 1 FROM posts
    WHERE posts.user_id = users.id
      AND posts.name LIKE '%golang%'
);
```

### Belongs To

Expression:

```
company.id = 10
```

SQL:

```sql
SELECT users.* FROM users
WHERE users.company_id IN (
    SELECT company.id FROM company WHERE company.id = 10
);
```

### Many To Many

Expression:

```
roles.name ~ 'admin'
```

SQL:

```sql
SELECT users.* FROM users
WHERE EXISTS (
    SELECT 1 FROM user_roles
    INNER JOIN roles ON user_roles.role_id = roles.id
    WHERE user_roles.user_id = users.id
      AND roles.name LIKE '%admin%'
);
```

---

## Multiple Conditions Across Relations

Example:

```
posts.created_at > '2025' AND posts.name ~ 'golang' AND company.id = 3
```

SQL:

```sql
SELECT users.* FROM users
WHERE EXISTS (
    SELECT 1 FROM posts
    WHERE posts.user_id = users.id
      AND posts.created_at > '2025'
      AND posts.name LIKE '%golang%'
)
AND users.company_id IN (
    SELECT company.id FROM company WHERE company.id = 3
);
```

> This can **merge** multiple conditions targeting the same relation into a single `EXISTS` for optimization.

---

## Limitations

* No nested `AND` / `OR` grouping beyond the top level.
* No `nil` comparisons.
* All relation paths must be valid according to the model definitions.

---

## Usage Idea

```go
builder, err := r.queryFactory.
    ForModel(&models.User{}).
    WithExpression(options.Expression)

countQuery, err := builder.Build()
_ = countQuery.Count(&total)

query, err := builder.
    WithPagination(options.Pagination).
    WithOrdering(options.Orders).
    Build()

_ = query.Preload("Roles").Find(&users)
```
