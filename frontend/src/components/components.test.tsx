import { fireEvent, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { expectNoAxeViolations } from '../test/render';
import { CalculatorShell } from './CalculatorShell';
import { Display } from './Display';
import { ErrorMessage } from './ErrorMessage';
import { Key } from './Key';
import { Keypad } from './Keypad';
import { LiveRegion } from './LiveRegion';
import { ModeTabs } from './ModeTabs';
import { ToolButton } from './ToolButton';

describe('Key', () => {
  it('exposes an accessible name containing the visible label', () => {
    render(<Key label="ln" name="ln natural logarithm" onPress={() => undefined} />);
    expect(screen.getByRole('button', { name: 'ln natural logarithm' })).toHaveTextContent('ln');
  });

  it('presses on click and keeps focus in the field on pointer down', async () => {
    const onPress = vi.fn();
    render(
      <>
        <input aria-label="field" />
        <Key label="7" name="7" onPress={onPress} />
      </>,
    );
    const field = screen.getByLabelText('field');
    await userEvent.click(field);
    await userEvent.click(screen.getByRole('button', { name: '7' }));
    expect(onPress).toHaveBeenCalledTimes(1);
    expect(field).toHaveFocus();
  });

  it('can be activated from the keyboard and then keeps focus', async () => {
    const onPress = vi.fn();
    render(<Key label="7" name="7" onPress={onPress} />);
    await userEvent.tab();
    await userEvent.keyboard('{Enter}');
    await userEvent.keyboard(' ');
    expect(onPress).toHaveBeenCalledTimes(2);
    expect(screen.getByRole('button')).toHaveFocus();
  });

  it('reports a pressed state only when asked', () => {
    const { rerender } = render(<Key label="a" name="a" onPress={() => undefined} />);
    expect(screen.getByRole('button')).not.toHaveAttribute('aria-pressed');
    rerender(<Key label="a" name="a" pressed onPress={() => undefined} />);
    expect(screen.getByRole('button')).toHaveAttribute('aria-pressed', 'true');
  });

  it('passes data attributes through', () => {
    render(<Key label="a" name="a" data-page="more" span={2} onPress={() => undefined} />);
    expect(screen.getByRole('button')).toHaveAttribute('data-page', 'more');
  });
});

describe('Keypad and CalculatorShell', () => {
  it('is a labelled group with a column count', () => {
    render(
      <Keypad label="Digits" columns={4}>
        <Key label="1" name="1" onPress={() => undefined} />
      </Keypad>,
    );
    expect(screen.getByRole('group', { name: 'Digits' })).toHaveAttribute('data-columns', '4');
  });

  it('renders children and an optional footer', () => {
    const { rerender } = render(<CalculatorShell>body</CalculatorShell>);
    expect(screen.getByText('body')).toBeInTheDocument();
    expect(screen.queryByRole('contentinfo')).not.toBeInTheDocument();
    rerender(<CalculatorShell footer="note">body</CalculatorShell>);
    expect(screen.getByText('note')).toBeInTheDocument();
  });
});

describe('Display', () => {
  it('shows a plain value and an optional secondary line', () => {
    render(<Display value="0.3" secondary="exact 3/10" label="Result" />);
    expect(screen.getByText('0.3')).toBeInTheDocument();
    expect(screen.getByText('exact 3/10')).toBeInTheDocument();
  });

  it('draws scientific notation and keeps the original for assistive technology', () => {
    render(<Display value="1.5e+30" />);
    expect(screen.getByText('1.5e+30')).toHaveClass('sr-only');
    expect(document.querySelector('sup')).toHaveTextContent('30');
  });

  it('marks itself busy and can be a live region', () => {
    render(<Display value="" busy live />);
    expect(screen.getByRole('status')).toHaveAttribute('aria-busy', 'true');
  });
});

describe('ErrorMessage and LiveRegion', () => {
  it('renders an alert only when there is a message', () => {
    const { rerender } = render(<ErrorMessage message={null} />);
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    rerender(<ErrorMessage message="Division by zero" id="e" />);
    expect(screen.getByRole('alert')).toHaveTextContent('Division by zero');
  });

  it('announces politely', () => {
    render(<LiveRegion message="Result: 4" />);
    expect(screen.getByRole('status')).toHaveTextContent('Result: 4');
  });
});

describe('ToolButton', () => {
  it('toggles aria-pressed and aria-expanded', () => {
    const onPress = vi.fn();
    render(
      <>
        <ToolButton label="DEG" name="DEG Degrees" pressed onPress={onPress} />
        <ToolButton label="History" name="History" expanded={false} onPress={onPress} />
      </>,
    );
    expect(screen.getByRole('button', { name: 'DEG Degrees' })).toHaveAttribute(
      'aria-pressed',
      'true',
    );
    expect(screen.getByRole('button', { name: 'History' })).toHaveAttribute(
      'aria-expanded',
      'false',
    );
    fireEvent.click(screen.getByRole('button', { name: 'DEG Degrees' }));
    expect(onPress).toHaveBeenCalled();
  });
});

describe('ModeTabs', () => {
  const tabs = [
    { id: 'a', label: 'Alpha' },
    { id: 'b', label: 'Beta' },
    { id: 'c', label: 'Gamma' },
  ];

  function Harness({
    initial = 'a',
    onSelect = () => undefined,
  }: {
    initial?: string;
    onSelect?: (id: string) => void;
  }) {
    return (
      <ModeTabs
        tabs={tabs}
        activeId={initial}
        onSelect={onSelect}
        tabId={(id) => `tab-${id}`}
        panelId={(id) => `panel-${id}`}
      />
    );
  }

  it('is a tablist with a roving tabindex', () => {
    render(<Harness initial="b" />);
    expect(screen.getByRole('tablist', { name: 'Calculator mode' })).toBeInTheDocument();
    expect(screen.getByRole('tab', { name: 'Beta' })).toHaveAttribute('tabindex', '0');
    expect(screen.getByRole('tab', { name: 'Alpha' })).toHaveAttribute('tabindex', '-1');
    expect(screen.getByRole('tab', { name: 'Beta' })).toHaveAttribute('aria-selected', 'true');
  });

  it.each([
    ['{ArrowRight}', 'a', 'b'],
    ['{ArrowRight}', 'c', 'a'],
    ['{ArrowLeft}', 'a', 'c'],
    ['{Home}', 'c', 'a'],
    ['{End}', 'a', 'c'],
  ])('%s from %s selects %s', async (key, from, to) => {
    const onSelect = vi.fn();
    render(<Harness initial={from} onSelect={onSelect} />);
    screen.getByRole('tab', { selected: true }).focus();
    await userEvent.keyboard(key);
    expect(onSelect).toHaveBeenCalledWith(to);
  });

  it('selects on click and ignores other keys', async () => {
    const onSelect = vi.fn();
    render(<Harness onSelect={onSelect} />);
    await userEvent.click(screen.getByRole('tab', { name: 'Gamma' }));
    expect(onSelect).toHaveBeenCalledWith('c');
    onSelect.mockClear();
    screen.getByRole('tab', { selected: true }).focus();
    await userEvent.keyboard('x');
    expect(onSelect).not.toHaveBeenCalled();
  });

  it('has no axe violations', async () => {
    const { container } = render(
      <>
        <Harness />
        <div role="tabpanel" id="panel-a" aria-labelledby="tab-a" />
      </>,
    );
    await expectNoAxeViolations(container);
  });
});
