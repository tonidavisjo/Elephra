import React from 'react';
import {JupyterFrontEnd} from '@jupyterlab/application';
import {IMainMenu} from '@jupyterlab/mainmenu';
import {Dialog, showDialog} from '@jupyterlab/apputils';
import {ElephraLogo} from '../../utils/components/Svgs';

namespace CommandIDs {
  export const openDocs = 'jupyterlab-elephra:open-docs';
  export const contactSupport = 'jupyterlab-elephra:contact-support';
}

export const init = (app: JupyterFrontEnd, mainMenu?: IMainMenu): void => {
  if (mainMenu) {
    app.commands.addCommand(CommandIDs.openDocs, {
      label: 'Elephra Docs',
      execute: () => {
        window.open('https://docs.elephra.com/latest/getting_started/');
      },
    });

    app.commands.addCommand(CommandIDs.contactSupport, {
      label: 'Contact Elephra Support',
      execute: () => {
        const title = (
          <div className="elephra-help-title">
            <ElephraLogo className="elephra-help-title-logo" />{' '}
            <h2>Elephra Support</h2>
          </div>
        );
        const body = (
          <div className="elephra-help-body">
            <span>
              Chat with us on{' '}
              <a
                href="https://slack.elephra.io"
                className="elephra-help-link"
              >
                Slack
              </a>
            </span>
            <span>
              Email us at{' '}
              <a
                href="mailto:support@elephra.com"
                className="elephra-help-link"
              >
                support@elephra.com
              </a>
            </span>
          </div>
        );

        return showDialog({
          title,
          body,
          buttons: [
            Dialog.createButton({
              label: 'Dismiss',
              className: 'jp-About-button jp-mod-reject jp-mod-styled',
            }),
          ],
        });
      },
    });

    const helpMenu = mainMenu.helpMenu;
    helpMenu.addGroup(
      [
        {
          command: CommandIDs.openDocs,
        },
        {
          command: CommandIDs.contactSupport,
        },
      ],
      20,
    );
  }
};
