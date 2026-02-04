import React from 'react';
import {AuthConfig, HealthCheck} from 'plugins/mount/types';
import {useConfig} from './hooks/useConfig';
import {infoIcon} from '../../../../utils/icons';

import {closeIcon} from '@jupyterlab/ui-components';
import LoadingDots from '../../../../utils/components/LoadingDots/LoadingDots';
import {KubernetesElephant} from '../../../../utils/components/Svgs';

type ConfigProps = {
  updateConfig: (shouldShow: AuthConfig) => void;
  healthCheck: HealthCheck;
  authConfig: AuthConfig;
  refresh: () => Promise<void>;
};

const Config: React.FC<ConfigProps> = ({
  updateConfig,
  healthCheck,
  authConfig,
  refresh,
}) => {
  const {
    addressField,
    setAddressField,
    errorMessage,
    setErrorMessage,
    shouldShowAddressInput,
    setShouldShowAddressInput,
    updatePachdAddress,
    callLogin,
    callLogout,
    status,
    loading,
    showAdvancedOptions,
    setShowAdvancedOptions,
    serverCa,
    setServerCa,
  } = useConfig(updateConfig, healthCheck, refresh);
  const authEnabled =
    status === 'HEALTHY_LOGGED_IN' || status === 'HEALTHY_LOGGED_OUT';
  return (
    <>
      <div className="elephra-mount-config-form-base">
        <div className="elephra-mount-config-heading">
          Elephra
          <span className="elephra-mount-config-subheading">
            Mount Extension
          </span>
        </div>
        <div className="elephra-mount-config-address-wrapper">
          {authConfig.pachd_address && !shouldShowAddressInput ? (
            <>
              <label
                htmlFor="pachd"
                className="elephra-mount-config-address-label"
              >
                Cluster Address
              </label>
              <span
                data-testid="Config__pachdAddress"
                className="elephra-mount-config-address"
              >
                {authConfig.pachd_address}
              </span>
              <button
                data-testid="Config__pachdAddressUpdate"
                className="elephra-button-link"
                onClick={() => setShouldShowAddressInput(true)}
              >
                Change Address
              </button>
            </>
          ) : (
            <div
              style={{
                width: '100%',
                display: 'flex',
                flexDirection: 'column',
              }}
            >
              <div
                style={{
                  width: '100%',
                  display: 'flex',
                  justifyContent: 'space-between',
                  marginBottom: '1rem',
                }}
              >
                <span
                  className="elephra-mount-config-subheading"
                  data-testid="Config__mountConfigSubheading"
                >
                  {authConfig.pachd_address
                    ? 'Update Configuration'
                    : 'Connect To a Cluster'}
                </span>

                {authConfig.pachd_address && (
                  <button
                    data-testid="Config__pachdAddressCancel"
                    className="elephra-button-link"
                    disabled={loading}
                    onClick={() => {
                      setErrorMessage('');
                      setAddressField('');
                      setServerCa('');
                      setShouldShowAddressInput(false);
                      setShowAdvancedOptions(false);
                    }}
                  >
                    <closeIcon.react tag="span" />
                  </button>
                )}
              </div>

              <label
                htmlFor="pachd"
                className="elephra-mount-config-address-label"
              >
                Cluster Address
              </label>
              <input
                className="elephra-input"
                data-testid="Config__pachdAddressInput"
                name="pachd"
                value={addressField}
                onInput={(e: any) => {
                  if (errorMessage) {
                    setErrorMessage('');
                  }
                  setAddressField(e.target.value);
                }}
                disabled={loading}
                placeholder="grpcs://example.elephra.com:30650"
              ></input>

              {showAdvancedOptions && (
                <div className="elephra-mount-config-advanced-settings">
                  <label
                    htmlFor="pachd"
                    className="elephra-mount-config-address-label"
                    style={{display: 'flex'}}
                  >
                    Server CAs
                    <div
                      className="elephra-mount-list-item-status-icon"
                      title="Optional, include if you manage your own certificates."
                    >
                      <infoIcon.react tag="span" />
                    </div>
                  </label>
                  <textarea
                    data-testid="Config__serverCaInput"
                    style={{maxHeight: '200px'}}
                    className="elephra-input"
                    value={serverCa}
                    onChange={(e: any) => {
                      setServerCa(e.target.value);
                    }}
                    disabled={loading}
                  ></textarea>
                </div>
              )}

              <div style={{paddingTop: '1rem'}}>
                {loading && (
                  <div
                    className="elephra-mount-list-item-status-icon"
                    style={{position: 'static'}}
                  >
                    <LoadingDots />
                  </div>
                )}
                <span className="elephra-mount-config-address-error">
                  {errorMessage}
                </span>
              </div>

              <div className="elephra-mount-config-advanced-settings-button">
                <button
                  data-testid="Config__advancedSettingsToggle"
                  className="elephra-button-link"
                  onClick={() => {
                    if (showAdvancedOptions) {
                      setServerCa('');
                    }
                    setShowAdvancedOptions(!showAdvancedOptions);
                  }}
                  disabled={loading}
                >
                  {showAdvancedOptions
                    ? 'Clear Advanced Settings'
                    : 'Use Advanced Settings'}
                </button>

                <button
                  data-testid="Config__pachdAddressSubmit"
                  className="elephra-button elephra-mount-config-set-address"
                  style={{width: '100px'}}
                  disabled={loading || !addressField}
                  onClick={updatePachdAddress}
                >
                  Set Address
                </button>
              </div>
            </div>
          )}
        </div>
        {authEnabled && !shouldShowAddressInput && (
          <div className="elephra-mount-login-container">
            {status === 'HEALTHY_LOGGED_IN' ? (
              <button
                data-testid="Config__logout"
                className="elephra-button"
                style={{width: '100px'}}
                disabled={loading}
                onClick={callLogout}
              >
                Logout
              </button>
            ) : (
              <button
                data-testid="Config__login"
                className="elephra-button"
                style={{width: '100px'}}
                disabled={loading}
                onClick={callLogin}
              >
                Login
              </button>
            )}
          </div>
        )}
      </div>
      <div className="elephra-mount-config-graphic-base">
        <div className="elephra-mount-config-graphic-container">
          <KubernetesElephant width="230px" height="230px" />
        </div>
      </div>
    </>
  );
};

export default Config;
