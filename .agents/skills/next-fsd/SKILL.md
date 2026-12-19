---
name: next-fsd
description:   Feature-Sliced Design (FSD) architecture for NextJS projects. Use when deciding where to place new code, which layer a module belongs to, how to structure slices and segments, handle cross-slice communication, or when scaffolding new Nuxt pages/features/entities. Covers layer mapping to Nuxt  conventions, the thin-page routing pattern, `src/` as FSD root. Activates on mentions of FSD, feature-sliced, layers, slices, architecture decisions, or when creating new features in a NextJS project that follows FSD structure.

---
# Feature-Sliced Design for NextJS

Official FSD docs: <https://feature-sliced.design/>
LLM reference: <https://feature-sliced.design/llms-full.t

Feature Sliced Design is a methodology for organizing frontend code that promotes scalability, maintainability, and clear separation of concerns. We've adapted the standard FSD approach to fit our specific needs and Next.js conventions.

## Core Principles

1. **Layered Architecture**: Code is organized into layers that represent different levels of abstraction
2. **Sliced Organization**: Within layers, code is organized into slices (feature modules)
3. **Domain Grouping**: Slices can be optionally grouped by domain for better organization
4. **Direct Imports - No Index.js or Barrel Files**: No index files within slices - only direct imports from slice folders are allowed
5. **Avoid Premature Abstraction**: Only create abstractions when they're actually needed (YAGNI principle)

## When to Create Each Layer

**Important**: We follow the YAGNI (You Aren't Gonna Need It) principle. Only create abstractions when there's a clear, current need for them.

### Views
- **Always start here**: Views are the entry point for pages and page sections
- Create a view slice when you need a new page or major page section
- Views can directly use features, entities, and shared code without widgets

### Widgets
- **Only create when needed by multiple views**: Widgets should be created when the same UI composition is needed in 2+ views
- If a UI block is only used in one view, keep it in that view's `ui/` folder
- Don't create a widget "just in case" - wait until you actually need it in multiple places

### Features
- **Only create when functionality is needed across multiple widgets/views**: Features should be created when the same business functionality is needed in 2+ widgets or views
- If functionality is only used in one view, keep it in that view's slice
- Don't extract to a feature until you have a second consumer

### Entities
- **Only create when needed by more than one feature, widget, or view**: Entities should be created when the same domain model is needed across multiple features, widgets, or views
- If a domain model is only used in one place, keep it in that slice's `model/` folder
- Extract to an entity only when you have multiple consumers across different slices

### Shared
- **Always available**: Shared code is for truly reusable, non-business-logic code
- Use shared for UI primitives, utilities, database connections, and API clients
- This is the exception - shared code doesn't require multiple consumers

### Decision Flow

```
Need a new page/section?
  → Create a VIEW

Need the same UI composition in 2+ views?
  → Extract to a WIDGET

Need the same functionality in 2+ widgets/views?
  → Extract to a FEATURE

Need the same domain model in 2+ features/widgets/views?
  → Extract to an ENTITY
```

## Layers

We use the following layers (from lowest to highest level):

### 1. **Shared** (`src/shared/`)
Reusable code that doesn't depend on business logic. Contains:
- UI components (buttons, inputs, dialogs, etc.)
- Utilities and helpers
- API clients and configurations
- Database schemas and connections
- Types and constants used across the application

**Example structure:**
```
shared/
  ├── ui/           # Reusable UI components
  ├── lib/          # Utility functions
  ├── api/          # API clients and configurations
  └── db/           # Database schemas and connections
```

### 2. **Entities** (`src/entities/`)
Business entities that represent core domain models. Contains:
- Entity-specific types and schemas
- Entity-specific utilities
- Entity-specific UI components (if reusable)

**⚠️ Only create when needed by more than one feature, widget, or view.**

**Example:**
```
entities/
  └── user/
      ├── model/    # User types and schemas
      ├── lib/      # User utilities
      └── ui/       # User-specific components
```

### 3. **Features** (`src/features/`)
User-facing functionality that implements business actions. Contains:
- Feature-specific logic
- Feature-specific UI components
- Server actions for the feature

**⚠️ Only create when functionality is needed across multiple widgets/views/etc.**

**Example:**
```
features/
  └── admin/
      └── create-module/
          ├── model/    # Feature types and schemas
          ├── lib/      # Feature utilities
          ├── actions/  # Server actions
          └── ui/       # Feature components
```

### 4. **Widgets** (`src/widgets/`)
Compositional UI blocks that combine multiple features and entities. Contains:
- Complex UI components
- Business logic composition
- Layout components

**⚠️ Only create when needed by multiple views.**

**Example:**
```
widgets/
  └── admin/
      └── module-list/
          ├── lib/      # Widget utilities
          └── ui/       # Widget components
```

### 5. **Views** (`src/views/`)
Full pages or page sections that combine widgets, features, and entities. This replaces the traditional "pages" folder in standard FSD.

**Example:**
```
views/
  └── admin/
      └── list-modules/
          ├── model/    # View types and schemas
          ├── lib/      # View utilities
          ├── actions/  # Server actions
          └── ui/       # View components
```

### 6. **Providers** (`src/providers/`)
Application-level providers and context providers. Contains:
- React context providers
- Theme providers
- Authentication providers
- Other global providers

**Example:**
```
providers/
  ├── theme/
  └── auth/
```

## Slice Structure

Each slice (feature, entity, widget, etc.) follows a consistent internal structure:

```
slice-name/
  ├── model/        # Types, schemas, and data models
  ├── lib/          # Utility functions and helpers
  ├── actions/      # Server actions (Next.js server actions)
  ├── server/       # Server functions (API routes, server utilities)
  └── ui/           # React components and hooks
```

### Naming conventions

- **kebab-case** everywhere: `user-profile`, `add-to-cart`, `product-card`
- Domain-first names, NOT technical: `auth` not `use-auth-hook`, `product` not `product-helpers`
- React components: **kebab-case** `login-tsx`, `product-card.tsx`
- Hooks/Utils: **camelCase** with `use` prefix: `useAuth.ts`, `useProductSearch.ts`,



### Slice Segments Explained

- **`model/`**: Contains TypeScript types, Zod schemas, and data models specific to the slice
- **`lib/`**: Contains utility functions, helpers, and business logic specific to the slice
- **`actions/`**: Contains Next.js server actions for server-side operations
- **`server/`**: Contains server-side functions, API route handlers, and server utilities
- **`ui/`**: Contains React components, hooks, and UI-related code

## Widget vs Feature decision

The critical question: **"Can the logic be used WITHOUT this specific UI?"**

### Widget — logic and UI are inseparable

- Always rendered as a unit
- Contains its own data fetching and state
- Reused across 2+ pages but always as a whole block

```
src/widgets/job-list/
  ui/
    JobList..ts          ← Fetches data, renders list, handles pagination
    JobListItem.ts      ← Presentational sub-component
  model/
    useJobList.ts        ← Encapsulated composable, not exported alone
  index.ts               ← Exports only <JobList />
```

### Feature — logic is standalone

- Composable works with any UI
- Default UI is provided but replaceable
- Logic can be used headlessly

```
src/features/search/
  model/
    useSearch.ts         ← Works standalone, any UI can consume it
  ui/
    SearchBar.ts        ← Default UI, receives state via props/inject
```

### Quick decision table

| Module | Widget or Feature? | Why |
|--------|-------------------|-----|
| Search with debounced results | Feature | `useSearch` powers different UIs |
| Infinite scroll product list | Widget | Fetch + render always together |
| Auth login form | Feature | `useAuth` reusable in modal, page, drawer |
| Navigation sidebar | Widget | Nav items + layout always coupled |
| Like/bookmark button | Feature | `useLike` works standalone |
| Dashboard stats panel | Widget | Chart + data always together |

---


## Domain Grouping

Within each layer, slices can be optionally grouped into domains for better organization:

```
features/
  ├── admin/          # Domain: admin features
  │   ├── create-module/
  │   └── delete-module/
  ├── user/           # Domain: user features
  │   └── update-profile/
  └── module/         # Domain: module features
      └── edit-content/
```

This is optional - simple slices can exist directly in the layer without domain grouping.

## Import Rules

### ✅ Allowed Imports

- **Same layer**: Can import from other slices in the same layer
- **Lower layers**: Can import from any lower layer (e.g., features can import from entities and shared)
- **Direct imports**: Direct imports from slice folders are allowed (no index files required)

### ❌ Forbidden Imports

- **Higher layers**: Cannot import from higher layers (e.g., entities cannot import from features)
- **Circular dependencies**: Avoid circular dependencies between slices

### Cross-slice communication patterns

When slices on the same layer need to coordinate:

- Extract to a lower layer — if two features share a concept, move it to entities or shared
- Composition at a higher layer — let a page or widget compose multiple features together


### Import Examples

```typescript
// ✅ Allowed: Feature importing from shared
import { Button } from "@/shared/ui/button";

// ✅ Allowed: Feature importing from entity
import { User } from "@/entities/user/model";

// ✅ Allowed: View importing from feature
import { CreateModuleDialog } from "@/features/admin/create-module/ui";

// ❌ Forbidden: Entity importing from feature
import { CreateModuleAction } from "@/features/admin/create-module/actions";
```

## Folder Structure Diagram

```
src/
├── app/                    # Next.js app router (routing only)
│   ├── admin/
│   │   └── modules/
│   │       └── [id]/
│   │           └── page.tsx
│   └── layout.tsx
│
├── shared/                  # Layer: Shared
│   ├── ui/                  # Reusable UI components
│   │   ├── button.tsx
│   │   ├── input.tsx
│   │   └── dialog.tsx
│   ├── lib/                 # Utilities
│   │   └── utils.ts
│   ├── api/                 # API clients
│   │   └── safe-action.ts
│   └── db/                  # Database
│       ├── index.ts
│       └── schema.ts
│
├── entities/                # Layer: Entities
│   ├── user/                # Domain: user
│   │   ├── model/
│   │   │   └── user-types.ts
│   │   ├── lib/
│   │   │   └── user-utils.ts
│   │   └── ui/
│   │       └── user-avatar.tsx
│   └── module/              # Domain: module
│       ├── model/
│       ├── lib/
│       └── ui/
│
├── features/                # Layer: Features
│   ├── admin/               # Domain: admin
│   │   └── create-module/   # Slice: create-module
│   │       ├── model/
│   │       │   └── create-module-schema.ts
│   │       ├── lib/
│   │       ├── actions/
│   │       │   └── create-module-action.ts
│   │       └── ui/
│   │           └── create-module-form.tsx
│   └── user/                # Domain: user
│       └── update-profile/
│           ├── model/
│           ├── lib/
│           ├── actions/
│           └── ui/
│
├── widgets/                  # Layer: Widgets
│   ├── admin/               # Domain: admin
│   │   └── module-list/     # Slice: module-list
│   │       ├── lib/
│   │       └── ui/
│   │           └── module-list.tsx
│   └── user/
│       └── profile-card/
│           ├── lib/
│           └── ui/
│
├── views/                   # Layer: Views (replaces "pages")
│   ├── admin/               # Domain: admin
│   │   └── list-modules/    # Slice: list-modules
│   │       ├── model/
│   │       ├── lib/
│   │       ├── actions/
│   │       └── ui/
│   │           └── list-modules-view.tsx
│   └── user/
│       └── profile/
│           ├── model/
│           ├── lib/
│           ├── actions/
│           └── ui/
│
└── providers/               # Layer: Providers
    ├── theme/
    │   └── theme-provider.tsx
    └── auth/
        └── auth-provider.tsx
```

## Visual Architecture Diagram

```
┌─────────────────────────────────────────────────────────┐
│                    App Router (Next.js)                 │
│              (Routing, Layouts, Metadata)               │
└─────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────┐
│                        Views                            │
│          (Page-level compositions)                      │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐   │
│  │ list-modules │  │  user-profile│  │  dashboard   │   │
│  └──────────────┘  └──────────────┘  └──────────────┘   │
└─────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────┐
│                       Widgets                           │
│        (Complex UI blocks, compositions)                │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐   │
│  │ module-list  │  │ profile-card │  │  sidebar     │   │
│  └──────────────┘  └──────────────┘  └──────────────┘   │
└─────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────┐
│                       Features                          │
│        (User-facing functionality)                      │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐   │
│  │create-module │  │update-profile│  │ delete-item  │   │
│  └──────────────┘  └──────────────┘  └──────────────┘   │
└─────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────┐
│                       Entities                          │
│           (Business domain models)                      │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐   │
│  │     user     │  │    module    │  │    page      │   │
│  └──────────────┘  └──────────────┘  └──────────────┘   │
└─────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────┐
│                       Shared                            │
│      (Reusable code, no business logic)                 │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐   │
│  │      UI      │  │     lib      │  │      db      │   │
│  └──────────────┘  └──────────────┘  └──────────────┘   │
└─────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────┐
│                      Providers                          │
│        (Global providers and contexts)                  │
│  ┌──────────────┐  ┌──────────────┐                     │
│  │    theme     │  │     auth     │                     │
│  └──────────────┘  └──────────────┘                     │
└─────────────────────────────────────────────────────────┘
```

## Common Mistakes

### 1. Putting FSD layers inside app/
Wrong: app/features/, app/entities/, app/widgets/, app/shared/. Right: FSD layers live top-level in src/. Only NextJS pages/routes go in app/.

#### 2. Fat page routes

Wrong: Putting full page implementations in app/products/[id].ts (200+ lines). Right: app/pages/ files are thin routing shells (5–25 lines) that import from src/views/.

### 3. Premature extraction

Wrong: Creating src/features/fancy-button because "it might be reused." Right: Keep in src/views/ until 3 actual usages prove the need.

### 4. Wrong layer

Wrong: Putting useProductSearch (standalone logic) in a widget. Right: Ask "can this logic work without THIS specific UI?" — yes means Feature.

### 5. Using Barrel Files (index.js/index.ts)

Wrong: `import { x } from '~~/src/features/auth'`. Right: Import directly from the source `import { x } from '~~/src/features/auth/lib/auth-utils'

### 6. Upward imports

Wrong: src/entities/user importing from src/features/auth. Right: Dependency flows only downward — entities never reference features.

### 7. Same-layer cross-imports

Wrong: src/features/profile importing from src/features/auth. Right: Extract shared concept to entities/ or use events.
### 8. Business logic in shared

Wrong: src/shared/lib/useAuth.ts, src/shared/lib/useProductSearch.ts. Right: Shared is for generic utilities only — zero business logic.
### 9. Relying on Nuxt auto-imports for FSD layers

Wrong: Expecting useAuth() to auto-resolve from src/features/auth/model/. Right: Use explicit imports via @/features/auth/ui public API.

### 10. Applying FSD outside src/

Wrong: Organizing app/composables/, app/middleware/, or server/ into FSD layers. Right: FSD lives exclusively top-level in src/. Everything else follows Next.JS conventions.

## Migration Guide

When migrating existing code to FSD:

1. **Identify the layer**: Determine which layer the code belongs to
2. **Identify the slice**: Determine the slice name and domain (if needed)
3. **Organize by segments**: Move code into appropriate segments (model, lib, actions, server, ui)
4. **Update imports**: Update all imports to use the new structure
5. **Test thoroughly**: Ensure all functionality still works after migration

## Examples

### Example: Creating a New Feature

**Scenario**: You need a "delete module" button that will be used in both the module list view and the module detail view.

**Step 1**: Start by implementing it in one view (e.g., `views/admin/list-modules/ui/delete-module-button.tsx`)

**Step 2**: When you need it in a second view, extract it to a feature:

```
features/
  └── admin/
      └── delete-module/
          ├── model/
          │   └── delete-module-schema.ts
          ├── lib/
          │   └── validate-deletion.ts
          ├── actions/
          │   └── delete-module-action.ts
          └── ui/
              └── delete-module-button.tsx
```

**Note**: If the delete functionality is only used in one view, keep it in that view's slice instead of creating a feature.

### Example: Using a Feature in a View

```typescript
// views/admin/list-modules/ui/list-modules-view.tsx
import { CreateModuleDialog } from "@/features/admin/create-module/ui";
import { DeleteModuleButton } from "@/features/admin/delete-module/ui";
import { ModuleList } from "@/widgets/admin/module-list/ui";

export function ListModulesView() {
  return (
    <div>
      <CreateModuleDialog />
      <ModuleList />
    </div>
  );
}
```

