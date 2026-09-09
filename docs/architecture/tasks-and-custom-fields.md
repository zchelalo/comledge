# Tasks and custom fields

Tasks are initially represented by articles whose type is configured for task
documentation. They do not form a separate hardcoded product concept.

## Intended task data

A task-capable article may have:

- a configurable workflow and current state;
- a primary responsible user;
- start, due, and completion dates;
- collaborators;
- structured custom fields;
- normal article title and rich content.

## Custom fields

Fields belong to an article type and are defined by authorized administrators.
Authors provide values but cannot change the type's field definitions. Planned
field types include text, number, boolean, date/datetime, single or multiple
selection, user, and multiple users.

Workflow states and custom fields are future capabilities. They require their own
schema, ports, validation, permissions, and audit behavior.
