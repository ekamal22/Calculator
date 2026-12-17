import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { ComponentType } from 'react';
import App from './App';
import { modes, type ModeDefinition } from './modes/registry';
import type { ModeProps } from './modes/types';
import { expectNoAxeViolations, fakeServices, response, servicesWith } from './test/render';
import type { ConvertResponse, CurrenciesResponse } from './api/currency';

const services = servicesWith(() => Promise.resolve(response('1', '1')));

/** Services for all three real modes, with a fixed currency list and a fixed conversion. */
const currencyList: CurrenciesResponse = {
  currencies: [
    { code: 'EUR', name: 'Euro' },
    { code: 'USD', name: 'United States Dollar' },
  ],
  rateDate: '2026-12-16',
  stale: false,
  source: 'European Central Bank via Frankfurter',
};
const allModes = fakeServices({
  scientific: { evaluate: () => Promise.resolve(response('1', '1')) },
  currency: {
    currencies: () => Promise.resolve(currencyList),
    convert: (request) =>
      Promise.resolve<ConvertResponse>({
        ...request,
        rate: '0.93423',
        result: '233.56',
        rateDate: '2026-12-16',
        fetchedAt: '2026-12-17T09:14:03Z',
        stale: false,
        source: currencyList.source,
      }),
  },
});

function Fake({ label }: { label: string }): ComponentType<ModeProps> {
  return function FakeMode({ active }: ModeProps) {
    return (
      <div>
        <input aria-label={`${label} field`} />
        <span>{active ? `${label} active` : `${label} hidden`}</span>
      </div>
    );
  };
}

const twoModes: readonly ModeDefinition[] = [
  { id: 'one', label: 'One', load: () => Promise.resolve({ default: Fake({ label: 'One' }) }) },
  { id: 'two', label: 'Two', load: () => Promise.resolve({ default: Fake({ label: 'Two' }) }) },
];

describe('App with the real registry', () => {
  it('shows Simple by default and lists the registered modes in order', async () => {
    render(<App services={services} />);
    expect(await screen.findByRole('group', { name: 'Simple calculator keys' })).toBeVisible();
    expect(screen.getAllByRole('tab').map((tab) => tab.textContent)).toEqual(
      modes.map((mode) => mode.label),
    );
    expect(screen.getByRole('heading', { level: 1, name: 'Calculator' })).toBeInTheDocument();
  });

  it('omits tabs when only Scientific is registered', async () => {
    render(<App services={services} modeList={modes.filter((mode) => mode.id === 'scientific')} />);
    expect(await screen.findByRole('textbox', { name: 'Expression' })).toBeVisible();
    expect(screen.queryByRole('tablist')).not.toBeInTheDocument();
  });

  it('keeps the real modes mounted and ignores keys in the hidden calculator', async () => {
    render(<App services={services} />);
    const user = userEvent.setup();
    await screen.findByRole('group', { name: 'Simple calculator keys' });
    await user.click(screen.getByRole('button', { name: '7' }));
    await user.click(screen.getByRole('tab', { name: 'Scientific' }));
    const expression = await screen.findByRole('textbox', { name: 'Expression' });
    await user.type(expression, '2');
    await user.click(screen.getByRole('tab', { name: 'Simple' }));
    expect(screen.getByRole('status', { name: 'Simple calculator display' })).toHaveTextContent(
      '7',
    );
    await user.click(screen.getByRole('tab', { name: 'Scientific' }));
    expect(expression).toHaveValue('2');
  });

  it('registers Simple, Scientific and Currency, in that order, each reachable by its hash', async () => {
    expect(modes.map((mode) => [mode.id, mode.label])).toEqual([
      ['simple', 'Simple'],
      ['scientific', 'Scientific'],
      ['currency', 'Currency'],
    ]);
    window.location.hash = '#currency';
    render(<App services={allModes} />);
    expect(await screen.findByRole('textbox', { name: 'Amount' })).toBeVisible();
    expect(screen.getByRole('tab', { name: 'Currency' })).toHaveAttribute('aria-selected', 'true');
    expect(screen.getAllByRole('tab').map((tab) => tab.textContent)).toEqual([
      'Simple',
      'Scientific',
      'Currency',
    ]);
  });

  it('keeps the state of all three modes while switching between them', async () => {
    render(<App services={allModes} />);
    const user = userEvent.setup();
    await screen.findByRole('group', { name: 'Simple calculator keys' });
    await user.click(screen.getByRole('button', { name: '7' }));

    await user.click(screen.getByRole('tab', { name: 'Scientific' }));
    await user.type(await screen.findByRole('textbox', { name: 'Expression' }), '2');

    await user.click(screen.getByRole('tab', { name: 'Currency' }));
    await waitFor(() => {
      expect(screen.getByRole('combobox', { name: 'From' })).toBeEnabled();
    });
    await user.type(screen.getByRole('textbox', { name: 'Amount' }), '250{Enter}');
    expect(await screen.findByText('233.56 EUR')).toBeInTheDocument();

    await user.click(screen.getByRole('tab', { name: 'Simple' }));
    expect(screen.getByRole('status', { name: 'Simple calculator display' })).toHaveTextContent(
      '7',
    );
    await user.click(screen.getByRole('tab', { name: 'Scientific' }));
    expect(screen.getByRole('textbox', { name: 'Expression' })).toHaveValue('2');
    await user.click(screen.getByRole('tab', { name: 'Currency' }));
    expect(screen.getByRole('textbox', { name: 'Amount' })).toHaveValue('250');
    expect(screen.getByText('233.56 EUR')).toBeInTheDocument();
  });

  it('has no axe violations on any of the three modes', async () => {
    const { container } = render(<App services={allModes} />);
    await screen.findByRole('group', { name: 'Simple calculator keys' });
    await expectNoAxeViolations(container);
    const user = userEvent.setup();
    await user.click(screen.getByRole('tab', { name: 'Scientific' }));
    await screen.findByRole('textbox', { name: 'Expression' });
    await expectNoAxeViolations(container);
    await user.click(screen.getByRole('tab', { name: 'Currency' }));
    await waitFor(() => {
      expect(screen.getByRole('combobox', { name: 'From' })).toBeEnabled();
    });
    await expectNoAxeViolations(container);
  });

  it('has no axe violations', async () => {
    const { container } = render(<App services={services} />);
    await screen.findByRole('group', { name: 'Simple calculator keys' });
    await expectNoAxeViolations(container);
  });

  it('falls back to the first mode for an unknown hash', async () => {
    window.location.hash = '#nonsense';
    render(<App services={services} />);
    expect(await screen.findByRole('group', { name: 'Simple calculator keys' })).toBeVisible();
  });
});

describe('App with several modes', () => {
  it('builds a tab bar from the registry and selects the first mode', async () => {
    render(<App services={services} modeList={twoModes} />);
    expect(await screen.findByText('One active')).toBeInTheDocument();
    expect(screen.getAllByRole('tab').map((t) => t.textContent)).toEqual(['One', 'Two']);
    expect(screen.queryByText('Two hidden')).not.toBeInTheDocument();
  });

  it('loads a mode on first visit, keeps it mounted afterwards, and updates the hash', async () => {
    render(<App services={services} modeList={twoModes} />);
    await screen.findByText('One active');
    await userEvent.type(screen.getByRole('textbox', { name: 'One field' }), 'kept');

    await userEvent.click(screen.getByRole('tab', { name: 'Two' }));
    expect(await screen.findByText('Two active')).toBeInTheDocument();
    expect(window.location.hash).toBe('#two');
    expect(screen.getByText('One hidden')).not.toBeVisible();

    await userEvent.click(screen.getByRole('tab', { name: 'One' }));
    expect(await screen.findByText('One active')).toBeInTheDocument();
    expect(screen.getByRole('textbox', { name: 'One field' })).toHaveValue('kept');
  });

  it('links each tab to its panel', async () => {
    render(<App services={services} modeList={twoModes} />);
    await screen.findByText('One active');
    const panel = screen.getByRole('tabpanel', { name: 'One' });
    expect(panel).toHaveAttribute('id', 'panel-one');
    expect(screen.getByRole('tab', { name: 'One' })).toHaveAttribute('aria-controls', 'panel-one');
    const unvisited = document.getElementById('panel-two');
    expect(screen.getByRole('tab', { name: 'Two' })).toHaveAttribute('aria-controls', 'panel-two');
    expect(unvisited).toHaveAttribute('role', 'tabpanel');
    expect(unvisited).toHaveAttribute('aria-labelledby', 'tab-two');
    expect(unvisited).not.toBeVisible();
    expect(unvisited).toBeEmptyDOMElement();
    expect(screen.getAllByRole('tabpanel')).toHaveLength(1);
    await userEvent.click(screen.getByRole('tab', { name: 'Two' }));
    expect(await screen.findByText('Two active')).toBeVisible();
    expect(screen.getByRole('tabpanel', { name: 'Two' })).toBe(unvisited);
  });

  it('starts on the mode named in the hash and follows hash changes', async () => {
    window.location.hash = '#two';
    render(<App services={services} modeList={twoModes} />);
    expect(await screen.findByText('Two active')).toBeInTheDocument();
    window.location.hash = '#one';
    window.dispatchEvent(new HashChangeEvent('hashchange'));
    await waitFor(() => {
      expect(screen.getByRole('tab', { name: 'One' })).toHaveAttribute('aria-selected', 'true');
    });
    expect(await screen.findByText('One active')).toBeInTheDocument();
  });

  it('has no axe violations with tabs', async () => {
    const { container } = render(<App services={services} modeList={twoModes} />);
    await screen.findByText('One active');
    await expectNoAxeViolations(container);
  });
});
