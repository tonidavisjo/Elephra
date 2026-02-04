describe('examples', () => {
  beforeEach(() => {
    cy.resetApp();
    cy.isAppReady();
  });

  it('Should open the elephra tutorial example notebook.', () => {
    cy.jupyterlabCommand('launcher:create');
    cy.findByText('Elephra Examples');
    cy.findAllByText('Intro to Elephra').first().click();
    cy.contains('h1', 'Intro to Elephra Tutorial Header');
  });

  it('Should open the elephra mount example notebook.', () => {
    cy.jupyterlabCommand('launcher:create');
    cy.findByText('Elephra Examples');
    cy.findAllByText('Mounting Data Repos').first().click();
    cy.contains('h1', 'Mounting Data Repos in Notebooks Header');
  });
});
