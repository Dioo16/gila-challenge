import { getAnalytics, isSupported } from 'firebase/analytics'
import { initializeApp } from 'firebase/app'
import { getAuth } from 'firebase/auth'

const firebaseConfig = {
  apiKey: 'AIzaSyB6jYQZhu13nLaSjyXGkO9K-fdntf5FgrI',
  authDomain: 'testegila.firebaseapp.com',
  projectId: 'testegila',
  storageBucket: 'testegila.firebasestorage.app',
  messagingSenderId: '615912272376',
  appId: '1:615912272376:web:e8944402e951d47b61260d',
  measurementId: 'G-HBRVSB5W2F',
}

export const firebaseApp = initializeApp(firebaseConfig)
export const firebaseAuth = getAuth(firebaseApp)

export function enableAnalytics() {
  if (typeof window === 'undefined') return
  void isSupported().then((ok) => {
    if (ok) getAnalytics(firebaseApp)
  })
}

enableAnalytics()
