/**
 * @see https://prettier.io/docs/configuration
 * @type {import("prettier").Config}
 */
const config = {
	plugins: ['@trivago/prettier-plugin-sort-imports'],
	importOrder: ['<BUILTIN_MODULES>', '<THIRD_PARTY_MODULES>', '^@/(.*)$', '^[./]'],
	importOrderSeparation: true,
	importOrderSortSpecifiers: true,
	singleQuote: true,
	useTabs: true,
	printWidth: 108,
	trailingComma: 'all',
	endOfLine: 'lf',
};

export default config;
