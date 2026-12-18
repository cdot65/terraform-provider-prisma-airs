import {test, expect} from '@playwright/test';

import catalog from '../product-catalog.json';
const entries = catalog.flatMap(product => [...product.resources, ...product.data_sources]);
const routes = [
  'overview/', 'getting-started/', ...['installation', 'configuration', 'quick-start', 'authentication'].map(name => `getting-started/${name}/`),
  ...entries.map(entry => `${entry.guide}/`), 'products/gateway/',
  ...['authentication', 'managing-security-profiles', 'model-security-workflow', 'red-team-testing', 'gateway-workflow', 'migration', 'import-and-state', 'troubleshooting'].map(name => `guides/${name}/`),
  'examples/', ...['workspaces-and-supply-chain', 'runtime-policy', 'directional-security-profile', 'native-targets', 'red-team-adapters', 'model-security', 'gateway', 'repository-configurations', 'gateway-workspaces', 'skill-scanning', 'skill-onboarding'].map(name => `examples/${name}/`),
  'reference/', ...['provider-configuration', 'environment-variables', 'error-handling'].map(name => `reference/${name}/`),
  'reference/generated/provider/', ...entries.map(entry => `reference/generated/${entry.name}/`),
  ...['architecture', 'documentation', 'design-parity', 'sdk-upgrade-verification', 'product-refactor-verification'].map(name => `development/${name}/`),
  'about/release-notes/', 'about/license/',
];

test('all old and new guide routes have correct canonical URLs', async ({request, baseURL}) => {
  for (const route of routes) {
    const response = await request.get(new URL(route, baseURL).href);
    expect(response.status(), route).toBe(200);
    const html = await response.text();
    expect(html, route).toContain('<h1');
    const canonical = html.match(/<link\b[^>]*rel=["']?canonical["']?[^>]*href=["']?([^"' >]+)/)?.[1];
    expect(canonical, route).toBe(`https://cdot65.github.io/terraform-provider-prisma-airs/${route}`);
  }
});

test('hero and all homepage paths reach provider-specific guides', async ({page}) => {
  const errors: string[] = [];
  page.on('pageerror', error => errors.push(error.message));
  await page.goto('./');
  await expect(page.locator('#hero-title')).toHaveText('Policy as code.Security under control.');
  await expect(page.locator('main > section').nth(1).locator('a')).toHaveCount(4);
  await expect(page.locator('.theme-doc-sidebar-container')).toHaveCount(0);
  const logo = page.getByRole('img', {name: 'Prisma AIRS Terraform shield and prism spectrum'});
  await expect(logo).toBeVisible();
  await expect.poll(() => logo.evaluate(element => element instanceof HTMLImageElement && element.complete && element.naturalWidth > 0)).toBe(true);
  const favicon = await page.locator('link[rel="icon"]').getAttribute('href');
  expect(favicon).toContain('/img/terraform-logo.png');
  expect((await page.request.get(new URL(favicon!, page.url()).href)).ok()).toBe(true);
  await page.getByRole('link', {name: 'Get started →', exact: true}).click();
  await expect(page.getByRole('heading', {name: 'Getting started', exact: true})).toBeVisible();
  await expect(page.locator('pre.language-hcl').first()).toContainText('prisma-airs_runtime_security_profile');
  await expect(page.locator('.theme-admonition').filter({hasText: 'Updated provider'})).toBeVisible();
  expect(errors).toEqual([]);
});

test('HCL highlights, callouts, architecture diagram, and authentication guide render', async ({page, request}) => {
  await page.goto('examples/native-targets/');
  await expect(page.locator('pre.language-hcl')).toContainText('response_stop_value');
  expect(await page.locator('pre.language-hcl .token').count()).toBeGreaterThan(10);
  await expect(page.locator('.theme-code-block').filter({has: page.locator('pre.language-hcl')}).getByRole('button', {name: /Copy code to clipboard/})).toBeAttached();
  await page.goto('resources/api-key/');
  await expect(page.locator('.theme-admonition').filter({hasText: 'only available after creation'})).toBeVisible();
  await page.goto('development/architecture/');
  await expect(page.locator('.docusaurus-mermaid-container svg')).toBeVisible();
  await page.goto('getting-started/authentication/');
  await expect(page.getByRole('link', {name: 'service-account creation guide'})).toBeVisible();
  await expect(page.locator('article')).toContainText('PANW_MGMT_CLIENT_SECRET');
  const notice = await request.get('licenses/NOTICE.txt');
  expect(notice.status()).toBe(200);
  expect(await notice.text()).toContain('Prisma AIRS Terraform documentation adaptation');
});

test('desktop articles use the shared reading width and mobile-only contents', async ({page}) => {
  await page.setViewportSize({width: 1440, height: 1000});
  await page.goto('getting-started/');
  await expect(page.locator('.theme-doc-toc-desktop')).toHaveCount(0);
  await expect(page.locator('.theme-doc-toc-mobile')).toBeHidden();
  expect(await page.locator('article').evaluate(element => element.getBoundingClientRect().width)).toBeGreaterThan(800);
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark');
});

test('reference catalog exposes every native family and sensitive fields', async ({page}) => {
  await page.goto('resources/red-team-target/');
  await expect(page.locator('.navbar__link--active')).toHaveText('Provider Reference');
  await page.goto('reference/generated/prisma-airs_red_team_target/');
  for (const family of ['openai', 'hugging_face', 'databricks', 'bedrock', 'custom', 'rest', 'streaming']) {
    await expect(page.locator(`h2#${family}`)).toBeVisible();
  }
  await page.goto('reference/generated/prisma-airs_runtime_deployment_profiles/');
  for (const field of ['profile_id', 'auth_code', 'details']) {
    await expect(page.locator('tr').filter({has: page.locator(`td:first-child code:text-is("${field}")`)})).toContainText('yes');
  }
});

for (const viewport of [{width: 1440, height: 1000}, {width: 1024, height: 768}, {width: 390, height: 844}]) {
  test(`homepage links and responsive pages work at ${viewport.width}px`, async ({page}) => {
    await page.setViewportSize(viewport);
    await page.goto('./');
    const links = await page.locator('main a').evaluateAll(elements => elements.map(element => (element as HTMLAnchorElement).href));
    for (const href of links) {
      const response = await page.goto(href);
      expect(response?.status()).toBe(200);
      await expect(page.locator('article h1')).toBeVisible();
    }
    await page.goto('reference/generated/prisma-airs_red_team_target/');
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(viewport.width);
    if (viewport.width === 390) {
      await expect(page.locator('.theme-doc-toc-mobile')).toBeVisible();
      await page.getByRole('button', {name: 'Toggle navigation bar'}).click();
      await expect(page.locator('.navbar-sidebar')).toBeVisible();
    }
  });
}

test('product navigation agrees with implemented coverage', async ({page}) => {
  await page.goto('reference/');
  for (const product of catalog) {
    await expect(page.getByRole('heading', {name: new RegExp(`^${product.label}`)})).toBeVisible();
    await expect(page.locator('.theme-doc-sidebar-container').getByRole('button', {name: product.label, exact: true})).toBeVisible();
    for (const entry of [...product.resources, ...product.data_sources]) {
      await expect(page.locator('article')).toContainText(entry.name);
    }
  }
  await page.goto('products/gateway/');
  await expect(page.locator('article')).toContainText('18 Gateway resources');
  await expect(page.locator('article')).toContainText('17 discovery data sources');
  await expect(page.locator('article')).toContainText('prisma-airs_gateway_workspace_settings');
});


test('Skill Scanning resource and data source have distinct exact schemas', async ({page}) => {
  await page.goto('reference/generated/prisma-airs_supply_chain_skill_scanning_instance/');
  await expect(page.locator('article')).toContainText('auth_code_version');
  await expect(page.locator('article')).toContainText('support_account_id');
  await page.goto('reference/generated/data-source-prisma-airs_supply_chain_skill_scanning_instance/');
  await expect(page.locator('article')).toContainText('result');
  await expect(page.locator('article')).not.toContainText('auth_code_version');
  await page.goto('guides/skill-scanning-workflow/');
  await expect(page.locator('article')).toContainText('original_state');
});


test('workspace resource and lookup expose distinct exact schemas', async ({page}) => {
  await page.goto('reference/generated/prisma-airs_gateway_workspace/');
  await expect(page.locator('article')).toContainText('scope_management');
  await expect(page.locator('article')).toContainText('scope_ownership_token');
  await page.goto('reference/generated/data-source-prisma-airs_gateway_workspace/');
  await expect(page.locator('article')).toContainText('workspace_id');
  await expect(page.locator('article')).not.toContainText('scope_management');
  await page.goto('examples/gateway-workspaces/');
  await expect(page.locator('article')).toContainText('scope_management');
  await page.goto('resources/gateway-workspace-settings/');
  await expect(page.locator('article')).toContainText('defaults');
  await page.goto('reference/generated/prisma-airs_gateway_workspace_settings/');
  await expect(page.locator('article')).toContainText('workspace_id');
  await expect(page.locator('article')).toContainText('slug');
});


test('catalog lookup and GPT/Claude lesson expose slug discovery without UUID inputs', async ({page}) => {
  await page.goto('reference/generated/prisma-airs_gateway_ai_providers/');
  await expect(page.locator('article')).toContainText('ids_by_slug');
  await page.goto('examples/gateway/');
  await expect(page.locator('article')).toContainText('0.11.0');
  await expect(page.locator('pre.language-hcl')).toContainText('prisma-airs_gateway_ai_providers');
  await expect(page.locator('pre.language-hcl')).toContainText('claude-opus-4-6');
  await expect(page.locator('pre.language-hcl')).toContainText('gpt-4.1');
  await expect(page.locator('pre.language-hcl')).not.toContainText('variable "ai_provider_id"');
  await expect(page.locator('article')).toContainText('"active" = 79');
  await expect(page.locator('article')).toContainText('gpt-4.1-2025-04-14');
  await expect(page.locator('article')).toContainText('successful Claude inference remains unverified');
});

test('adapter ownership, lookup, and execution guide have distinct lifecycle contracts', async ({page}) => {
  await page.goto('reference/generated/prisma-airs_red_team_adapter/');
  await expect(page.locator('article')).toContainText('Exact resource attributes');
  await expect(page.locator('article')).toContainText('validation_prompt');
  await page.goto('reference/generated/data-source-prisma-airs_red_team_adapter/');
  await expect(page.locator('article')).toContainText('Exact data source attributes');
  await expect(page.locator('article')).not.toContainText('validation_prompt');
  await page.goto('examples/red-team-adapters/');
  await expect(page.locator('article')).toContainText('draft path creates just the adapter');
  await expect(page.locator('article')).toContainText('Use provider v0.12.0 or later');
  await expect(page.locator('pre.language-hcl')).toContainText('var.activate ? 1 : 0');
});
