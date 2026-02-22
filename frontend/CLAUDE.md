# Frontend Rules

## Directory Structure

```
frontend/src/
├─ features/                    # Feature modules
│  └─ {domain}/
│     ├─ components/            # Feature-specific components
│     ├─ hooks/                 # Feature-specific hooks
│     ├─ api/                   # API call functions
│     ├─ types.ts               # Feature-specific types
│     └─ index.ts               # Public exports
├─ shared/                      # Shared across features
│  ├─ components/               # Reusable UI components
│  ├─ hooks/                    # Shared hooks
│  ├─ utils/                    # Utility functions
│  └─ types/                    # Shared type definitions
├─ App.tsx
└─ main.tsx
```

## Code Style

- Biome handles formatting and linting (auto-applied by hooks)
- Run manually: `npm run lint:fix`

## Component Guidelines

- Use functional components with hooks (no class components)
- Prefer named exports over default exports
- Colocate component-specific types in the same file or feature `types.ts`

## Testing

- Framework: Vitest + Testing Library + MSW
- Test files: `{component}.test.tsx` colocated in feature directories
- Run: `npm test`

## TypeScript

- Strict mode enabled — never use `any` unless absolutely necessary
- Prefer `interface` for object shapes, `type` for unions/intersections
- Use explicit return types for exported functions
