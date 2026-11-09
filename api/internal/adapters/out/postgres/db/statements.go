// This file is hand-written, unlike the rest of the package: sqlc generates the
// statements as unexported constants, and a test that has to EXPLAIN the very statement
// the repository runs cannot reach one. Exporting it here keeps the test from holding a
// copy of the SQL that could drift from the generated one.
package db

// ListSubjectsSQL is the text of the ListSubjects statement (C30).
const ListSubjectsSQL = listSubjects
