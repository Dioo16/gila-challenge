import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describeFeature, loadFeature } from '@amiceli/vitest-cucumber'
import { expect, vi } from 'vitest'
import App from '../App'
import { updateProfile } from '../test/firebase-mock'
import { featurePath, finishScenarios } from '../test/feature'
import { resetBrowser } from '../test/reset'
import { signInShopper } from '../test/render'
import { signInWithEmailAndPassword } from '../test/firebase-mock'

vi.mock('../services/api/api', async () => {
  const actual = await vi.importActual<typeof import('../services/api/api')>('../services/api/api')
  const { withApiMock } = await import('../test/mock-api')
  return withApiMock(actual)
})

const feature = await loadFeature(featurePath(import.meta.url, 'auth.feature'))

function openShop(path = '/') {
  window.history.pushState({}, '', path)
  return render(<App />)
}

describeFeature(feature, ({ Scenario, BeforeEachScenario, AfterEachScenario }) => {
  BeforeEachScenario(() => {
    resetBrowser()
  })
  finishScenarios(AfterEachScenario)
  let shopper = userEvent.setup({ delay: null })

  Scenario('Guest is sent to the login form', ({ Given, When, Then }) => {
    Given('a guest opens the shop', () => {
      openShop('/')
    })
    When('they open the cart', async () => {
      shopper = userEvent.setup({ delay: null })
      await shopper.click(await screen.findByRole('link', { name: '0 in cart' }))
    })
    Then('they see the login form', async () => {
      expect(await screen.findByRole('heading', { name: 'Sign in' })).toBeInTheDocument()
    })
  })

  Scenario('Wrong password is explained', ({ Given, When, Then }) => {
    Given('a guest is on the login form', () => {
      openShop('/login')
    })
    When('they sign in with an unknown password', async () => {
      signInWithEmailAndPassword.mockRejectedValueOnce(
        Object.assign(new Error('bad'), { code: 'auth/invalid-credential' }),
      )
      shopper = userEvent.setup({ delay: null })
      await screen.findByRole('heading', { name: 'Sign in' })
      await shopper.type(screen.getByRole('textbox', { name: 'Email' }), 'ada@example.com')
      await shopper.type(screen.getByLabelText('Password'), 'secret1')
      await shopper.click(screen.getByRole('button', { name: 'Sign in' }))
    })
    Then('they see "Invalid email or password"', async () => {
      expect(await screen.findByText('Invalid email or password')).toBeInTheDocument()
    })
  })

  Scenario('Creating an account sends the name to Firebase', ({ Given, When, Then }) => {
    Given('a guest is on the create account form', () => {
      openShop('/register')
    })
    When('they register as "Ada" with email "ada@example.com" and password "secret1"', async () => {
      shopper = userEvent.setup({ delay: null })
      await screen.findByRole('heading', { name: 'Create account' })
      await shopper.type(screen.getByRole('textbox', { name: 'Name' }), 'Ada')
      await shopper.type(screen.getByRole('textbox', { name: 'Email' }), 'ada@example.com')
      await shopper.type(screen.getByLabelText('Password'), 'secret1')
      await shopper.click(screen.getByRole('button', { name: 'Create account' }))
    })
    Then('Firebase receives the display name "Ada"', async () => {
      await waitFor(() => {
        expect(updateProfile).toHaveBeenCalledWith(expect.anything(), { displayName: 'Ada' })
      })
    })
  })

  Scenario('Signed-in shopper can open their account and log out', ({ Given, When, Then }) => {
    Given('a shopper named "Ada" is signed in', async () => {
      openShop('/')
      await signInShopper()
      expect(await screen.findByText('Hello, Ada')).toBeInTheDocument()
    })
    When('they open their account', async () => {
      shopper = userEvent.setup({ delay: null })
      await shopper.click(screen.getByRole('link', { name: 'Account' }))
    })
    Then('they see the name "Ada"', async () => {
      expect(await screen.findByRole('heading', { name: 'Your account' })).toBeInTheDocument()
      expect(screen.getByText('Ada')).toBeInTheDocument()
    })
    When('they log out', async () => {
      await shopper.click(screen.getByRole('button', { name: 'Logout' }))
    })
    Then('they see the sign-in link', async () => {
      expect(await screen.findByRole('link', { name: /sign in/i })).toBeInTheDocument()
    })
  })
})
