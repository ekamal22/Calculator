import { useEffect, useId, useMemo, useReducer } from 'react';
import { CalculatorShell } from '../../components/CalculatorShell';
import { ErrorMessage } from '../../components/ErrorMessage';
import { LiveRegion } from '../../components/LiveRegion';
import { ToolButton } from '../../components/ToolButton';
import { createSafeStorage } from '../../lib/storage';
import type { ModeProps } from '../types';
import { validateAmount } from './amount';
import styles from './CurrencyMode.module.css';
import { currencyLabel, staleNotice } from './format';
import { savePair } from './pair';
import { initialState, reducer, visibleResponse } from './reducer';
import { ResultPanel } from './ResultPanel';
import { useConversion } from './useConversion';
import { useCurrencies } from './useCurrencies';

/**
 * Currency mode: an amount, two currencies and the converted result. A form
 * mode with native controls rather than a keypad. State transitions live in the
 * reducer, requests in the two hooks; this component wires them to the DOM.
 */
export default function CurrencyMode({ active }: ModeProps) {
  const [state, dispatch] = useReducer(reducer, initialState);
  const { retry: retryList } = useCurrencies(state.list, dispatch, active);
  const { sendNow } = useConversion(state, dispatch, active);
  const storage = useMemo(() => createSafeStorage(), []);
  const ids = useId();
  const amountId = `${ids}-amount`;
  const amountErrorId = `${ids}-amount-error`;
  const fromId = `${ids}-from`;
  const toId = `${ids}-to`;

  const ready = state.list.kind === 'ready';
  const { from, to } = state;
  useEffect(() => {
    if (ready) savePair(storage, { from, to });
  }, [ready, from, to, storage]);

  const check = validateAmount(state.amountText);
  const amountError = check.kind === 'invalid' ? check.message : null;
  const response = visibleResponse(state);
  const status = state.status;
  const currencies = state.list.kind === 'ready' ? state.list.currencies : [];

  const failed = state.list.kind === 'error';
  const emptyText = ready
    ? 'Enter an amount to convert'
    : failed
      ? 'Currencies could not be loaded'
      : 'Loading currencies';

  const options = (
    <>
      {currencies.map((currency) => (
        <option key={currency.code} value={currency.code}>
          {currencyLabel(currency)}
        </option>
      ))}
    </>
  );
  const placeholder = (
    <option value="">{failed ? 'Currencies unavailable' : 'Loading currencies'}</option>
  );

  return (
    <CalculatorShell
      footer={
        <>
          Rates: European Central Bank daily reference rates via{' '}
          <a
            className={styles['footerLink']}
            href="https://frankfurter.dev"
            target="_blank"
            rel="noopener noreferrer"
          >
            Frankfurter
          </a>
          . Not real-time or tradable quotes.
        </>
      }
    >
      <form
        className={styles['form']}
        noValidate
        onSubmit={(event) => {
          event.preventDefault();
          sendNow();
        }}
      >
        <div className={styles['field']}>
          <label className={styles['label']} htmlFor={amountId}>
            Amount
          </label>
          <input
            id={amountId}
            className={`${styles['control'] ?? ''} ${styles['amount'] ?? ''}`}
            type="text"
            inputMode="decimal"
            autoComplete="off"
            autoCorrect="off"
            spellCheck={false}
            enterKeyHint="go"
            placeholder="0.00"
            value={state.amountText}
            disabled={state.list.kind === 'error'}
            onChange={(event) => {
              dispatch({ type: 'typed', text: event.target.value });
            }}
            aria-invalid={amountError ? true : undefined}
            aria-describedby={amountError ? amountErrorId : undefined}
          />
          <ErrorMessage id={amountErrorId} message={amountError} />
        </div>

        <div className={styles['pair']}>
          <div className={styles['field']}>
            <label className={styles['label']} htmlFor={fromId}>
              From
            </label>
            <select
              id={fromId}
              className={styles['control']}
              value={ready ? state.from : ''}
              disabled={!ready}
              onChange={(event) => {
                dispatch({ type: 'picked', side: 'from', code: event.target.value });
              }}
            >
              {ready ? options : placeholder}
            </select>
          </div>
          <ToolButton
            className={styles['swap']}
            label="Swap"
            name="Swap currencies"
            disabled={!ready}
            onPress={() => {
              dispatch({ type: 'swapped' });
            }}
          />
          <div className={styles['field']}>
            <label className={styles['label']} htmlFor={toId}>
              To
            </label>
            <select
              id={toId}
              className={styles['control']}
              value={ready ? state.to : ''}
              disabled={!ready}
              onChange={(event) => {
                dispatch({ type: 'picked', side: 'to', code: event.target.value });
              }}
            >
              {ready ? options : placeholder}
            </select>
          </div>
        </div>
      </form>

      <ResultPanel response={response} updating={status.kind === 'loading'} emptyText={emptyText} />

      {status.kind === 'stale' ? (
        <div className={styles['notice']}>
          <span>{staleNotice(status.response)}</span>
          <ToolButton label="Retry" name="Retry" onPress={sendNow} />
        </div>
      ) : null}

      {status.kind === 'error' ? (
        <div className={styles['problem']}>
          <ErrorMessage message={status.message} />
          <ToolButton label="Retry" name="Retry" onPress={sendNow} />
        </div>
      ) : null}

      {state.list.kind === 'error' ? (
        <div className={styles['problem']}>
          <ErrorMessage message={state.list.message} />
          <ToolButton label="Retry" name="Retry loading currencies" onPress={retryList} />
        </div>
      ) : null}

      <LiveRegion message={state.announcement} />
    </CalculatorShell>
  );
}
