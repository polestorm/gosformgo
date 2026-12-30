# 0029 Checklist

Status: direction accepted (Michał, 2026-12-16), details [P]

## Context

An audit, a delivery acceptance, an equipment review and cleaning are a list of questions with the same set of answers.
With separate `<choice>` and `<edit>` fields the program would need two fields for every question, and the questions
often come from a database.

## Decision

1. **[P] One element `<checklist>`**, and in the program one field `sform.Checklist`: `Answers` is a map from the
   question's value to the answer and comment. The questions are `<item>` in the file or `source` from the program.
2. **[P] The file describes the answers: `<answer value label tone comment>`.** `tone` is a meaning from the same list
   as in `<note>`. Without `<answer>` there are "Tak" (Yes), "Nie" (No) and "Nie dotyczy" (Not applicable) in the
   window language.
3. **[P] `comment` says whether the answer has a comment**: `none` (default), `optional` or `required`. A written
   comment stays visible after the answer changes, so nothing is lost or gets into the record unnoticed.
4. **[P] Only the default button shows what is missing**: a count in the message, a mark at each such question and the
   cursor in the first one. After that the message updates live. `required` demands an answer to all questions; a
   required comment always applies.
5. **[P] A disabled question is skipped**: it is visible, but it does not count and does not wait for an answer.
6. **[P] An answer can be withdrawn** with × or Delete, because a slip by one row must not leave an answer that nobody
   gave.
7. **[U] Icons at the answers on request (`icons="true"`), chosen by meaning** (`tone`), without naming the icon.
   [P] The icon replaces the circle, and the colour of the meaning fills the selected answer. An answer without `tone`
   keeps the circle. The program can replace the drawing in `App.Icons`.
8. **[U] The notation is flat, and the order in the file applies on the page** (Michał, 2026-12-16): questions in the
   order of `<item>`, answers in the order of `<answer>`. `<item>` and `<answer>` may be interleaved, without grouping
   nodes.

## What this does not cover

- Sections of the list: several lists in groups or tabs.
- Attachments and deadlines at a question. A nonconformity from an audit is a separate record.
- Points and a score: the program computes them.
