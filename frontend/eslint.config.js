import tseslint from 'typescript-eslint'

export default [{
  files: ['src/**/*.{ts,tsx}'],
  languageOptions: { parser: tseslint.parser },
  rules: {
    'no-eval': 'error',
    'no-restricted-syntax': [
      'error',
      { selector: "JSXAttribute[name.name='dangerouslySetInnerHTML']", message: 'Use React text nodes.' },
    ],
  },
}]
