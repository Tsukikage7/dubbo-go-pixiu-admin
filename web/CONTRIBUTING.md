<!--
  Licensed to the Apache Software Foundation (ASF) under one or more
  contributor license agreements.  See the NOTICE file distributed with
  this work for additional information regarding copyright ownership.
  The ASF licenses this file to You under the Apache License, Version 2.0
  (the "License"); you may not use this file except in compliance with
  the License.  You may obtain a copy of the License at

      http://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
-->

# Contributing to Dubbo Go Pixiu Admin

Thank you for your interest in contributing to Dubbo Go Pixiu Admin! This document provides guidelines and instructions for contributing.

## Code of Conduct

This project follows the [Apache Software Foundation Code of Conduct](https://www.apache.org/foundation/policies/conduct.html). By participating, you are expected to uphold this code.

## How to Contribute

### Reporting Issues

Before creating an issue, please check the existing issues to avoid duplicates. When reporting an issue, please include:

- A clear and descriptive title
- Steps to reproduce the issue
- Expected behavior vs actual behavior
- Environment information (OS, Node.js version, browser, etc.)
- Screenshots if applicable

### Submitting Changes

1. **Fork the repository** and create your branch from `main`.

2. **Set up the development environment**:
   ```bash
   cd web
   npm install
   npm run dev
   ```

3. **Make your changes**:
   - Follow the existing code style
   - Write clear, descriptive commit messages
   - Add tests if applicable
   - Update documentation if needed

4. **Test your changes**:
   ```bash
   npm run lint
   npm run type-check
   npm run build
   ```

5. **Submit a Pull Request**:
   - Provide a clear description of the changes
   - Reference any related issues
   - Ensure all CI checks pass

### Commit Message Guidelines

We follow the [Conventional Commits](https://www.conventionalcommits.org/) specification:

```
<type>(<scope>): <subject>

<body>

<footer>
```

Types:
- `feat`: A new feature
- `fix`: A bug fix
- `docs`: Documentation changes
- `style`: Code style changes (formatting, etc.)
- `refactor`: Code changes that neither fix bugs nor add features
- `perf`: Performance improvements
- `test`: Adding or updating tests
- `chore`: Maintenance tasks

Example:
```
feat(listener): add protocol type column to listener table

- Added protocol type display with color-coded tags
- Updated i18n translations for protocol types

Closes #123
```

## Development Guidelines

### Code Style

- Use TypeScript for all new code
- Follow the existing project structure
- Use functional components with hooks in React
- Use Ant Design components consistently
- Support both English and Chinese (i18n)

### Project Structure

```
web/
├── src/
│   ├── api/          # API hooks and types
│   ├── components/   # Reusable components
│   ├── hooks/        # Custom React hooks
│   ├── layouts/      # Layout components
│   ├── locales/      # i18n translation files
│   ├── pages/        # Page components
│   ├── stores/       # State management
│   └── utils/        # Utility functions
├── public/           # Static assets
└── package.json
```

### Testing

- Write unit tests for utility functions
- Write integration tests for complex components
- Ensure tests pass before submitting PR

### Documentation

- Update README if adding new features
- Add JSDoc comments for public APIs
- Update i18n files for new text content

## License

By contributing, you agree that your contributions will be licensed under the [Apache License 2.0](LICENSE).

## Getting Help

- Join the [Apache Dubbo](https://dubbo.apache.org/) community
- Ask questions in GitHub Issues
- Check existing documentation and issues first

Thank you for contributing to Dubbo Go Pixiu Admin!
