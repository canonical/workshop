.. _ref_sdkcraft_login:


.. meta::
   :description: Reference documentation for the 'sdkcraft login' command

sdkcraft login
--------------

Log in to the SDK Store

.. rubric:: Usage

.. code-block:: console

   $ sdkcraft login [--export EXPORT]

.. rubric:: Description

Log in to the SDK Store.

SDKcraft will prompt for your Ubuntu One email address and password
(and a one-time password, if two-factor authentication is enabled).

The login command requires a working keyring on the system it is used on.
As an alternative, export 'SDKCRAFT_STORE_CREDENTIALS'
with the exported credentials.

If `--export <file>` is used, the credentials are written to that file
instead of being stored in the local keyring, and nothing is persisted
locally. This is suitable for CI/CD environments:

    export SDKCRAFT_STORE_CREDENTIALS=$(cat <FILE>)

.. rubric:: Flags

--export

   Export the SDK Store credentials to a file instead of the local keyring


.. rubric:: Examples

Log in interactively:

.. code-block:: console

   $ sdkcraft login

Export credentials for CI:

.. code-block:: console

   $ sdkcraft login --export credentials.txt
