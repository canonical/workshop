.. _ref_workshop_launch:


.. meta::
   :description: Reference documentation for the 'workshop launch' command

workshop launch
---------------

Construct one or many workshops using their definitions.

.. rubric:: Usage

.. code-block:: console

   $ workshop launch <WORKSHOP>... [flags]

.. rubric:: Description

This command constructs the workshops listed as arguments by going over their
definitions and installing their components. For each workshop, it:

- Checks the workshop definition and identifies necessary actions

- Retrieves the required components, such as base and SDKs

- Runs SDK setup hooks to initialize the working state

- On success, ties the workshop to the project and starts it


The "--wait-on-error" option pauses the launch if an error occurs.
Thus, you can fix the error and resume the operation or abort and revert it.
This option can only be used with a single workshop.
If multiple workshops are listed and an error occurs,
the operation is aborted and no workshops are constructed.
Also, if you change the workshop definition while fixing the error,
you must abort the operation and restart from scratch.


Notes:

- Names listed as arguments must match respective "name:" values in definitions.

- To update an existing workshop, use "workshop refresh" instead.

- SDKs are installed in the order they are listed in the definition.

- Profiles are merged into the definition without changing the definition
  file. The "default" profile, if it exists, always applies first.
  Conflicting values cause an error, and "--plan" shows the merged result.

.. rubric:: Examples

Launch the "nimble" and "jazzy" workshops in the current project directory:

.. code-block:: console

   $ workshop launch nimble jazzy

The name is optional if the project has only one workshop:

.. code-block:: console

   $ workshop launch

Launch with profiles merged into the definition:

.. code-block:: console

   $ workshop launch --profile=go,tools nimble

Show the merged definition without launching:

.. code-block:: console

   $ workshop launch --plan --profile=go nimble


.. rubric:: Flags

--abort

   Abort the previously paused operation, reverting any changes.

--continue

   Continue the previously paused operation.

--no-wait

   Return the change ID, don't wait for the operation to finish.

--plan

   Print the merged definitions without making any changes.

--profile

   Merge the named profiles into the definitions, in order; "default" always applies first.

--verbose

   Combine stdout and stderr output from hooks.

--wait-on-error

   Pause the operation on error; to resume, use "--continue" or "--abort".

