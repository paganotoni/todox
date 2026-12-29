import { expect } from 'e2e';
import { test as base } from '@e2e-dev/web';
import type config from './e2e.config.ts';

const test = base.extend<{}, {}, typeof config>({});

test.describe('todos', { tags: ['todos'] }, () => {
  test.beforeEach(async ({ app, services }) => {
    await services.db.reset();
    await app.open('/');
  });

  const first = 'Buy groceries';
  const second = 'Write release notes';
  const updated = 'Publish release notes';

  const createTodo = async (
    screen: Parameters<Parameters<typeof test>[1]>[0]['screen'],
    content: string,
  ) => {
    await screen.getByPlaceholder('Add a task and press Enter...').fill(content);
    await screen.getByRole('button', 'Add task').tap();
    await screen.getByRole('listitem').filter({ hasText: content }).waitFor();
  };

  test('renders the empty state and loads the stylesheet', async ({ request, screen }) => {
    const css = await request.get('/public/application.css');

    await expect(screen.getByRole('heading', 'TodoX')).toBeVisible();
    await expect(screen.getByText('All clear')).toBeVisible();
    expect(css.status).toBe(200);
  });

  test('creates a todo and clears the input', async ({ screen }) => {
    const input = screen.getByPlaceholder('Add a task and press Enter...');
    await input.fill(first);
    await screen.getByRole('button', 'Add task').tap();
    await screen.getByRole('listitem').filter({ hasText: first }).waitFor();

    await expect(screen.getByRole('listitem')).toHaveCount(1);
    await expect(screen.getByRole('listitem').filter({ hasText: first })).toBeVisible();
    await expect(screen.getByText('All clear')).not.toBeVisible();
    await expect(input).toHaveValue('');
  });

  test('marks a todo as completed', async ({ screen }) => {
    await createTodo(screen, first);
    await createTodo(screen, second);

    const firstRow = screen.getByRole('listitem').filter({ hasText: first });
    const secondRow = screen.getByRole('listitem').filter({ hasText: second });

    await secondRow.getByRole('checkbox').check();

    await expect(secondRow.getByRole('checkbox')).toBeChecked();
    await expect(firstRow.getByRole('checkbox')).not.toBeChecked();
  });

  test('reopens a completed todo', async ({ screen }) => {
    await createTodo(screen, first);
    await createTodo(screen, second);

    const firstRow = screen.getByRole('listitem').filter({ hasText: first });
    const secondRow = screen.getByRole('listitem').filter({ hasText: second });

    await secondRow.getByRole('checkbox').check();
    await secondRow.getByRole('checkbox').waitFor();

    await secondRow.getByRole('checkbox').uncheck();

    await expect(secondRow.getByRole('checkbox')).not.toBeChecked();
    await expect(firstRow.getByRole('checkbox')).not.toBeChecked();
  });

  test('edits a todo', async ({ screen }) => {
    await createTodo(screen, first);
    await createTodo(screen, second);

    const firstRow = screen.getByRole('listitem').filter({ hasText: first });
    const secondRow = screen.getByRole('listitem').filter({ hasText: second });

    await secondRow.getByText(second).tap();
    const editInput = screen.getByRole('listitem').filter({ has: screen.getByRole('button', 'Save') }).getByRole('textbox');
    await editInput.waitFor();
    await editInput.fill(updated);
    await screen.getByRole('button', 'Save').tap();
    await screen.getByRole('listitem').filter({ hasText: updated }).waitFor();

    await expect(screen.getByRole('listitem').filter({ hasText: updated })).toBeVisible();
    await expect(screen.getByRole('listitem').filter({ hasText: second })).toHaveCount(0);
    await expect(firstRow).toBeVisible();
  });

  test('cancels editing a todo with Escape', async ({ browser, screen }) => {
    await createTodo(screen, first);

    const row = screen.getByRole('listitem').filter({ hasText: first });
    await row.getByText(first).tap();
    await screen.getByRole('button', 'Save').waitFor();

    await browser.keyboard.press('Escape');

    await expect(screen.getByRole('button', 'Save')).not.toBeVisible();
    await expect(row).toBeVisible();
  });

  test('searches todos by keyword', async ({ screen }) => {
    await createTodo(screen, first);
    await createTodo(screen, second);

    const search = screen.getByPlaceholder('Search tasks...');
    await search.fill('groceries');
    await search.press('End');

    await expect(screen.getByRole('listitem').filter({ hasText: first })).toBeVisible();
    await expect(screen.getByRole('listitem').filter({ hasText: second })).toHaveCount(0);
  });

  test('deletes a todo after confirming the dialog', async ({ browser, screen }) => {
    await createTodo(screen, first);
    await createTodo(screen, second);

    const firstRow = screen.getByRole('listitem').filter({ hasText: first });
    const secondRow = screen.getByRole('listitem').filter({ hasText: second });

    await browser.onDialog('accept');
    await secondRow.getByText('Delete').tap();

    await expect(screen.getByRole('listitem').filter({ hasText: second })).toHaveCount(0);
    await expect(firstRow).toBeVisible();
  });
});
