describe('help', () => {
  beforeEach(() => {
    cy.resetApp();
    cy.isAppReady();
  });

  it('Should open the elephra docs from the help menu.', () => {
    cy.findAllByText('Help').first().click();
    cy.findByText('Elephra Docs');
  });

  it('Should open contact support modal from the help menu.', () => {
    cy.findAllByText('Help').first().click();
    cy.findByText('Contact Elephra Support').click();
    cy.findByText('Chat with us on');
    cy.findByText('Slack')
      .should('have.prop', 'href')
      .and('include', 'https://slack.elephra.io');
    cy.findByText('Email us at');
    cy.findByText('support@elephra.com').should(
      'have.prop',
      'href',
      'mailto:support@elephra.com',
    );
  });
});
